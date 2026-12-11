package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type Config struct {
	Name, Role, Direction, Address, Endian, Framing, Pattern, Filename string
	Port, Size, Seconds                                                int
	Rates                                                              []int
	File                                                               []byte
}

func (c Config) validate() error {
	if strings.TrimSpace(c.Name) == "" || len(c.Name) > 120 {
		return errors.New("소켓 이름을 입력하세요 (최대 120바이트)")
	}
	if c.Role != "server" && c.Role != "client" {
		return errors.New("역할을 선택하세요")
	}
	if c.Direction != "tx" && c.Direction != "rx" && c.Direction != "both" {
		return errors.New("방향을 선택하세요")
	}
	if c.Endian != "little" && c.Endian != "big" || c.Framing != "fw" && c.Framing != "full" {
		return errors.New("Endian 또는 헤더 형식이 잘못되었습니다")
	}
	ip := net.ParseIP(c.Address)
	if ip == nil || ip.To4() == nil || c.Role == "client" && ip.IsUnspecified() {
		return errors.New("유효한 IPv4 주소를 입력하세요")
	}
	if c.Port < 1 || c.Port > 65535 {
		return errors.New("포트 범위는 1–65535입니다")
	}
	if c.Size < 1 || c.Size > maxPayload {
		return fmt.Errorf("메시지 크기는 1–%d바이트입니다", maxPayload)
	}
	if c.Direction != "rx" {
		if c.Seconds < 1 || c.Seconds > 86400 || len(c.Rates) < 1 || len(c.Rates) > 100 {
			return errors.New("시험 시간(1–86400초)과 1개 이상의 목표 속도를 확인하세요")
		}
		for _, r := range c.Rates {
			if r < 1 || r > 100000 || uint64(r)*1000000*uint64(c.Seconds) < uint64(c.Size*8) {
				return errors.New("목표 속도는 1–100000 Mbps이며 한 단계에 메시지 한 개 이상이 필요합니다")
			}
		}
		if len(c.File) != 0 && len(c.File) != c.Size {
			return errors.New("파일 크기와 메시지 크기가 다릅니다")
		}
		if len(c.File) == 0 && len(c.Pattern) == 0 {
			return errors.New("반복할 텍스트나 파일을 선택하세요")
		}
	}
	return nil
}
func (c Config) addr() string { return net.JoinHostPort(c.Address, strconv.Itoa(c.Port)) }

type peer struct {
	conn    net.Conn
	sending bool
}
type operation struct {
	ctx      context.Context
	cancel   context.CancelFunc
	listener net.Listener
	peers    map[*peer]bool
}
type Sample struct {
	T      int64
	Tx, Rx float64
}
type endpoint struct {
	id             int
	cfg            Config
	op             *operation
	state, detail  string
	tx, rx         atomic.Uint64
	prevTx, prevRx uint64
	history        []Sample
}
type Event struct{ Time, Name, Text string }
type PeerView struct {
	Address string
	Sending bool
}
type View struct {
	ID                                                             int
	Name, Role, Direction, Address, Endian, Framing, State, Detail string
	Size, Seconds                                                  int
	Rates                                                          []int
	Active, CanSend                                                bool
	Peers                                                          []PeerView
	Tx, Rx                                                         float64
	TxBytes, RxBytes                                               uint64
	History                                                        []Sample
}
type model struct {
	mu      sync.Mutex
	next    int
	sockets map[int]*endpoint
	events  []Event
	results []Result
	history []Sample
}

func newModel() *model { return &model{sockets: make(map[int]*endpoint)} }
func capped[T any](list []T, item T, n int) []T {
	if len(list) == n {
		copy(list, list[1:])
		list = list[:n-1]
	}
	return append(list, item)
}
func stamp() string { return time.Now().Format("2006-01-02 15:04:05") }
func (m *model) event(e *endpoint, msg string) {
	m.events = capped(m.events, Event{stamp(), e.cfg.Name, msg}, 100)
}
func (m *model) put(id int, c Config) (int, error) {
	if err := c.validate(); err != nil {
		return 0, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if id == 0 {
		m.next++
		id = m.next
		m.sockets[id] = &endpoint{id: id, state: "idle"}
	}
	e := m.sockets[id]
	if e == nil {
		return 0, errors.New("소켓을 찾을 수 없습니다")
	}
	if e.op != nil {
		return 0, errors.New("연결을 종료한 뒤 설정을 변경하세요")
	}
	e.cfg = c
	e.detail = ""
	e.state = "idle"
	m.event(e, "소켓 설정 저장")
	return id, nil
}
func (m *model) start(id int) error {
	m.mu.Lock()
	e := m.sockets[id]
	if e == nil || e.op != nil {
		m.mu.Unlock()
		return errors.New("이미 활성 상태이거나 존재하지 않는 소켓입니다")
	}
	c := e.cfg
	ctx, cancel := context.WithCancel(context.Background())
	op := &operation{ctx: ctx, cancel: cancel, peers: make(map[*peer]bool)}
	e.op = op
	e.state = "connecting"
	e.detail = ""
	m.event(e, "연결 시작 "+c.addr())
	m.mu.Unlock()
	go func() {
		if c.Role == "server" {
			l, err := (&net.ListenConfig{}).Listen(ctx, "tcp4", c.addr())
			if err != nil {
				m.fail(e, op, err)
				return
			}
			defer l.Close()
			m.mu.Lock()
			if e.op != op {
				m.mu.Unlock()
				return
			}
			op.listener = l
			e.state = "listening"
			m.event(e, "수신 대기 "+l.Addr().String())
			m.mu.Unlock()
			for {
				conn, err := l.Accept()
				if err != nil {
					m.fail(e, op, err)
					return
				}
				m.attach(e, op, conn, c)
			}
		} else {
			conn, err := (&net.Dialer{Timeout: 8 * time.Second}).DialContext(ctx, "tcp4", c.addr())
			if err != nil {
				m.fail(e, op, err)
				return
			}
			m.attach(e, op, conn, c)
		}
	}()
	return nil
}
func (m *model) closeLocked(e *endpoint) {
	op := e.op
	if op == nil {
		return
	}
	e.op = nil
	op.cancel()
	if op.listener != nil {
		op.listener.Close()
	}
	for p := range op.peers {
		p.conn.Close()
	}
}
func (m *model) fail(e *endpoint, op *operation, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if e.op != op {
		return
	}
	m.closeLocked(e)
	e.state = "error"
	e.detail = err.Error()
	m.event(e, "오류 · "+e.detail)
}
func (m *model) record(c Config, p *peer, r Result) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r.Time = stamp()
	r.Name = c.Name
	r.Peer = p.conn.RemoteAddr().String()
	m.results = capped(m.results, r, 500)
}
func (m *model) attach(e *endpoint, op *operation, conn net.Conn, c Config) {
	m.mu.Lock()
	if e.op != op {
		m.mu.Unlock()
		conn.Close()
		return
	}
	p := &peer{conn: conn}
	op.peers[p] = true
	e.state = "connected"
	e.detail = ""
	m.event(e, "연결됨 · "+conn.RemoteAddr().String())
	m.mu.Unlock()
	go func() {
		err := receive(conn, c, e, func(r Result) { m.record(c, p, r) })
		conn.Close()
		m.mu.Lock()
		defer m.mu.Unlock()
		if e.op != op {
			return
		}
		delete(op.peers, p)
		msg := "상대 연결 해제 · " + conn.RemoteAddr().String()
		if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, net.ErrClosed) {
			msg += " · " + err.Error()
		}
		e.detail = msg
		m.event(e, msg)
		if c.Role == "client" {
			m.closeLocked(e)
			e.state = "disconnected"
		} else if len(op.peers) == 0 {
			e.state = "listening"
		}
	}()
}
func (m *model) send(ids []int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(ids) == 0 {
		return errors.New("시험할 소켓을 선택하세요")
	}
	// Validate the entire selection under the same lock before starting any sender.
	seen := make(map[int]bool, len(ids))
	for _, id := range ids {
		e := m.sockets[id]
		if e == nil || seen[id] {
			return errors.New("소켓 선택을 다시 확인하세요")
		}
		seen[id] = true
		if e.op == nil || len(e.op.peers) == 0 || e.cfg.Direction == "rx" {
			return fmt.Errorf("%s 소켓에서 송신할 수 없습니다. 연결과 방향을 확인하세요", e.cfg.Name)
		}
		for p := range e.op.peers {
			if p.sending {
				return fmt.Errorf("%s 소켓은 이미 시험 중입니다", e.cfg.Name)
			}
		}
	}
	start := make(chan struct{})
	for _, id := range ids {
		m.startSendLocked(m.sockets[id], start)
	}
	close(start)
	return nil
}

func (m *model) startSendLocked(e *endpoint, start <-chan struct{}) {
	c, op := e.cfg, e.op
	for p := range op.peers {
		p.sending = true
		go func(p *peer) {
			<-start
			var err error
			for _, r := range c.Rates {
				err = sendTrial(op.ctx, p.conn, c, r, e, func(row Result) { m.record(c, p, row) })
				if err != nil {
					break
				}
			}
			m.mu.Lock()
			defer m.mu.Unlock()
			p.sending = false
			if e.op != op {
				return
			}
			if err != nil {
				p.conn.Close()
				m.event(e, "송신 중단 · "+err.Error())
			} else {
				m.event(e, "송신 시험 완료 · "+p.conn.RemoteAddr().String())
			}
		}(p)
	}
	m.event(e, "송신 시험 시작")
}
func (m *model) stop(id int, remove bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	e := m.sockets[id]
	if e == nil {
		return errors.New("소켓을 찾을 수 없습니다")
	}
	if remove && e.op != nil {
		return errors.New("연결을 종료한 뒤 삭제하세요")
	}
	m.closeLocked(e)
	e.state = "stopped"
	e.detail = ""
	if remove {
		m.event(e, "소켓 삭제")
		delete(m.sockets, id)
	} else {
		m.event(e, "사용자가 연결 종료")
	}
	return nil
}
func (m *model) sample(now time.Time, seconds float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	total := Sample{T: now.UnixMilli()}
	for _, e := range m.sockets {
		tx, rx := e.tx.Load(), e.rx.Load()
		s := Sample{total.T, float64(tx-e.prevTx) * 8 / 1e6 / seconds, float64(rx-e.prevRx) * 8 / 1e6 / seconds}
		e.prevTx = tx
		e.prevRx = rx
		e.history = capped(e.history, s, 60)
		total.Tx += s.Tx
		total.Rx += s.Rx
	}
	m.history = capped(m.history, total, 60)
}
func (m *model) viewsLocked() []View {
	rows := make([]View, 0, len(m.sockets))
	for _, e := range m.sockets {
		c := e.cfg
		v := View{ID: e.id, Name: c.Name, Role: c.Role, Direction: c.Direction, Address: c.addr(), Endian: c.Endian, Framing: c.Framing, Size: c.Size, Seconds: c.Seconds, Rates: c.Rates, State: e.state, Detail: e.detail, Active: e.op != nil, TxBytes: e.tx.Load(), RxBytes: e.rx.Load(), History: e.history}
		if len(e.history) > 0 {
			s := e.history[len(e.history)-1]
			v.Tx = s.Tx
			v.Rx = s.Rx
		}
		if e.op != nil {
			v.CanSend = len(e.op.peers) > 0 && c.Direction != "rx"
			for p := range e.op.peers {
				v.Peers = append(v.Peers, PeerView{p.conn.RemoteAddr().String(), p.sending})
				if p.sending {
					v.CanSend = false
				}
			}
			sort.Slice(v.Peers, func(i, j int) bool { return v.Peers[i].Address < v.Peers[j].Address })
		}
		rows = append(rows, v)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].ID < rows[j].ID })
	return rows
}
