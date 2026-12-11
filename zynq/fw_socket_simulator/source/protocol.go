package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"strconv"
	"time"
)

const (
	headerBytes = 32
	maxPayload  = 65536 - headerBytes
	magic       = 0x4c41534f
	begin       = 0x424e4301
	data        = 0x424e4302
	end         = 0x424e4303
)

type codec struct{ fields, envelope binary.ByteOrder }

func wire(c Config) codec {
	var fields binary.ByteOrder = binary.LittleEndian
	if c.Endian == "big" {
		fields = binary.BigEndian
	}
	envelope := fields
	if c.Framing == "fw" {
		envelope = binary.LittleEndian
	}
	return codec{fields, envelope}
}

type frame struct {
	kind, rate, size uint32
	run, seq         uint64
}

func (w codec) put(p []byte, f frame) {
	w.envelope.PutUint32(p, magic)
	w.fields.PutUint32(p[4:], f.kind)
	w.fields.PutUint64(p[8:], f.run)
	w.fields.PutUint64(p[16:], f.seq)
	w.fields.PutUint32(p[24:], f.rate)
	w.envelope.PutUint32(p[28:], f.size)
}
func (w codec) get(p []byte) (frame, error) {
	f := frame{w.fields.Uint32(p[4:]), w.fields.Uint32(p[24:]), w.envelope.Uint32(p[28:]), w.fields.Uint64(p[8:]), w.fields.Uint64(p[16:])}
	if w.envelope.Uint32(p) != magic || !((f.kind == end && f.size == 8) || ((f.kind == data || f.kind == begin) && f.size > 0 && f.size <= maxPayload)) {
		return f, errors.New("프레임 형식·Endian 또는 메시지 길이가 맞지 않습니다")
	}
	return f, nil
}

type Result struct {
	Time, Name, Peer, Direction, Run, Status    string
	Goal, Size                                  uint32
	Expected, Count, Missing, Sequence, Corrupt uint64
	Actual, Sender                              float64
}

func speed(n uint64, size uint32, d time.Duration) float64 {
	if d <= 0 {
		return 0
	}
	return float64(n) * float64(size) * 8 / d.Seconds() / 1e6
}
func until(ctx context.Context, t time.Time, timer *time.Timer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	d := time.Until(t)
	if d <= 0 {
		return nil
	}
	timer.Reset(d)
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func sendTrial(ctx context.Context, conn net.Conn, c Config, rate int, e *endpoint, done func(Result)) (err error) {
	w := wire(c)
	n := uint32(c.Size)
	duration := time.Duration(c.Seconds) * time.Second
	total := uint64(rate) * 1000000 * uint64(c.Seconds) / (uint64(n) * 8)
	if total == 0 {
		return errors.New("설정한 시간과 속도로 메시지 한 개를 보낼 수 없습니다")
	}
	buf := make([]byte, headerBytes+c.Size)
	body := buf[headerBytes:]
	if len(c.File) > 0 {
		copy(body, c.File)
	} else {
		for i := range body {
			body[i] = c.Pattern[i%len(c.Pattern)]
		}
	}
	run := uint64(time.Now().UnixNano())
	h := frame{begin, uint32(rate), n, run, total}
	w.put(buf, h)
	if err = conn.SetWriteDeadline(time.Now().Add(2*duration + 30*time.Second)); err != nil {
		return err
	}
	defer conn.SetWriteDeadline(time.Time{})
	if _, err = conn.Write(buf); err != nil {
		return err
	}
	start := time.Now()
	var sent uint64
	var elapsed time.Duration
	defer func() {
		if elapsed == 0 {
			elapsed = time.Since(start)
		}
		status := "송신 완료"
		if err != nil {
			status = "송신 중단"
		}
		done(Result{Direction: "TX", Run: strconv.FormatUint(run, 10), Goal: uint32(rate), Size: n, Expected: total, Count: sent, Missing: total - sent, Actual: speed(sent, n, elapsed), Status: status})
	}()
	h.kind = data
	w.put(buf, h)
	timer := time.NewTimer(time.Hour)
	timer.Stop()
	defer timer.Stop()
	for i := uint64(0); i < total; i++ {
		if err = until(ctx, start.Add(time.Duration(float64(duration)*float64(i)/float64(total))), timer); err != nil {
			return err
		}
		w.fields.PutUint64(buf[16:], i+1)
		if _, err = conn.Write(buf); err != nil {
			return err
		}
		sent++
		e.tx.Add(uint64(n))
	}
	if err = until(ctx, start.Add(duration), timer); err != nil {
		return err
	}
	elapsed = time.Since(start)
	var finish [headerBytes + 8]byte
	h.kind = end
	h.seq = total
	h.size = 8
	w.put(finish[:], h)
	w.fields.PutUint64(finish[headerBytes:], uint64(elapsed))
	_, err = conn.Write(finish[:])
	return err
}

type trial struct {
	r        Result
	id, last uint64
	start    time.Time
	pattern  []byte
}

func (t *trial) finish(status string, done func(Result)) {
	r := t.r
	if r.Expected >= r.Count {
		r.Missing = r.Expected - r.Count
	} else if r.Expected != 0 {
		r.Sequence++
	}
	if t.pattern == nil {
		status = "시작 프레임 누락"
	}
	r.Actual = speed(r.Count, r.Size, time.Since(t.start))
	if status == "END" {
		status = "PASS"
		if r.Missing+r.Sequence+r.Corrupt != 0 || r.Actual < 0.98*float64(r.Goal) || r.Sender < 0.98*float64(r.Goal) {
			status = "FAIL"
		}
	}
	r.Status = status
	done(r)
}
func receive(conn net.Conn, c Config, e *endpoint, done func(Result)) error {
	w := wire(c)
	var h [headerBytes]byte
	var buf []byte
	var t *trial
	defer func() {
		if t != nil {
			t.finish("미완료", done)
		}
	}()
	for {
		deadline := time.Time{}
		if t != nil {
			deadline = time.Now().Add(12 * time.Second)
		}
		if err := conn.SetReadDeadline(deadline); err != nil {
			return err
		}
		if n, err := io.ReadFull(conn, h[:]); err != nil {
			var timeout net.Error
			if n == 0 && t != nil && errors.As(err, &timeout) && timeout.Timeout() {
				t.finish("종료 프레임 누락", done)
				t = nil
				continue
			}
			return err
		}
		f, err := w.get(h[:])
		if err != nil {
			return err
		}
		if c.Direction == "tx" {
			return errors.New("송신 전용 소켓에 시험 프레임이 수신됐습니다")
		}
		if cap(buf) < int(f.size) {
			buf = make([]byte, f.size)
		}
		buf = buf[:f.size]
		if _, err = io.ReadFull(conn, buf); err != nil {
			return err
		}
		if f.kind == begin {
			if t != nil {
				t.finish("종료 프레임 누락", done)
				t = nil
			}
			if f.rate == 0 || f.seq == 0 {
				return errors.New("시작 프레임의 개수 또는 속도가 0입니다")
			}
			t = &trial{r: Result{Direction: "RX", Run: strconv.FormatUint(f.run, 10), Goal: f.rate, Size: f.size, Expected: f.seq}, id: f.run, start: time.Now(), pattern: bytes.Clone(buf)}
			continue
		}
		if f.kind == data {
			e.rx.Add(uint64(f.size))
		}
		if t == nil || f.run != t.id {
			if t != nil {
				t.finish("종료 프레임 누락", done)
			}
			t = &trial{r: Result{Direction: "RX", Run: strconv.FormatUint(f.run, 10), Goal: f.rate}, id: f.run, start: time.Now()}
			if f.kind == data {
				t.r.Size = f.size
			}
		}
		if f.rate != t.r.Goal {
			t.r.Sequence++
		}
		if f.kind == end {
			if t.pattern == nil {
				t.r.Expected = f.seq
			} else if f.seq != t.r.Expected {
				t.r.Sequence++
			}
			t.r.Sender = speed(t.r.Expected, t.r.Size, time.Duration(w.fields.Uint64(buf)))
			t.finish("END", done)
			t = nil
			continue
		}
		if f.seq > t.last && (t.pattern == nil || f.seq <= t.r.Expected) {
			t.r.Count++
			t.last = f.seq
		} else {
			t.r.Sequence++
		}
		if t.pattern != nil && !bytes.Equal(buf, t.pattern) {
			t.r.Corrupt++
		}
	}
}
