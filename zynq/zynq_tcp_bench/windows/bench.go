// One-way TCP payload throughput benchmark for the Zynq FW relay.
package main

import (
	"bytes"
	"encoding/binary"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	size   = 4096
	header = 32
	magic  = 0x4C41534F
	begin  = 0x424E4301
	data   = 0x424E4302
	end    = 0x424E4303
)

var le = binary.LittleEndian

// The two PCs use the reserved FW header bytes for measurement metadata.
// BEGIN carries a copy of the payload to check; END carries the elapsed sender time.
func putHeader(b []byte, kind uint32, run, seq uint64, rate, length uint32) {
	le.PutUint32(b, magic)
	le.PutUint32(b[4:], kind)
	le.PutUint64(b[8:], run)
	le.PutUint64(b[16:], seq)
	le.PutUint32(b[24:], rate)
	le.PutUint32(b[28:], length)
}

func mbps(count uint64, elapsed time.Duration) float64 {
	if elapsed <= 0 {
		return 0
	}
	return float64(count) * size * 8 / elapsed.Seconds() / 1e6
}

func sendRun(conn net.Conn, payload []byte, rate int, duration time.Duration) error {
	run := uint64(time.Now().UnixNano())
	total := uint64(float64(rate) * 1e6 * duration.Seconds() / (size * 8))
	if total == 0 {
		return fmt.Errorf("duration too short for rate")
	}
	frame := make([]byte, header+size)
	copy(frame[header:], payload)
	putHeader(frame, begin, run, total, uint32(rate), size)
	if err := conn.SetWriteDeadline(time.Now().Add(2*duration + 30*time.Second)); err != nil {
		return err
	}
	if _, err := conn.Write(frame); err != nil {
		return err
	}
	t0 := time.Now()
	putHeader(frame, data, run, 0, uint32(rate), size)
	for i := uint64(0); i < total; i++ {
		// Absolute deadlines average out Windows sleep jitter. Late writes
		// are included in the reported elapsed time.
		due := t0.Add(time.Duration(float64(duration) * float64(i) / float64(total)))
		if delay := time.Until(due); delay > 0 {
			time.Sleep(delay)
		}
		le.PutUint64(frame[16:], i+1)
		if _, err := conn.Write(frame); err != nil {
			return err
		}
	}
	if delay := time.Until(t0.Add(duration)); delay > 0 {
		time.Sleep(delay)
	}
	elapsed := time.Since(t0)
	putHeader(frame, end, run, total, uint32(rate), 8)
	le.PutUint64(frame[header:], uint64(elapsed))
	if _, err := conn.Write(frame[:header+8]); err != nil {
		return err
	}
	fmt.Printf("A run=%d target=%d sent=%d actual_Mbps=%.2f\n", run, rate, total, mbps(total, elapsed))
	return nil
}

func sender(args []string) error {
	f := flag.NewFlagSet("send", flag.ContinueOnError)
	to := f.String("to", "", "board IPv4:port")
	rates := f.String("rates", "10,50,100", "comma-separated target payload Mbps")
	seconds := f.Int("seconds", 30, "seconds per rate")
	pattern := f.String("text", "ZYNQ", "UTF-8 pattern repeated to fill 4096 bytes")
	file := f.String("file", "", "use an exact 4096-byte payload file")
	if err := f.Parse(args); err != nil {
		return err
	}
	if f.NArg() != 0 || *to == "" || *seconds < 1 || *seconds > 86400 {
		return fmt.Errorf("set -to board-IP:19420 and -seconds 1..86400")
	}
	var steps []int
	for _, v := range strings.Split(*rates, ",") {
		rate, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil || rate < 1 || rate > 100000 {
			return fmt.Errorf("invalid target Mbps %q", v)
		}
		steps = append(steps, rate)
	}
	payload := make([]byte, size)
	if *file != "" {
		b, err := os.ReadFile(*file)
		if err != nil {
			return err
		}
		if len(b) != size {
			return fmt.Errorf("payload file must be exactly %d bytes", size)
		}
		copy(payload, b)
	} else {
		if *pattern == "" {
			return fmt.Errorf("empty -text")
		}
		for i := 0; i < size; i++ {
			payload[i] = (*pattern)[i%len(*pattern)]
		}
	}
	conn, err := net.DialTimeout("tcp4", *to, 8*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	for i, rate := range steps {
		if i > 0 {
			time.Sleep(2 * time.Second)
		}
		if err := sendRun(conn, payload, rate, time.Duration(*seconds)*time.Second); err != nil {
			return err
		}
	}
	return nil
}

type trial struct {
	senderElapsed                               time.Duration
	id, expected, last, unique, badSeq, corrupt uint64
	rate                                        uint32
	start                                       time.Time
	pattern                                     [size]byte
}

const columns = "run,target_Mbps,expected,unique,missing,sequence_errors,corrupt,seconds,A_Mbps,B_Mbps,result"

func (t *trial) report(reason string, out *os.File) error {
	elapsed := time.Since(t.start)
	speed := mbps(t.unique, elapsed)
	senderSpeed := mbps(t.expected, t.senderElapsed)
	missing := t.expected - t.unique
	status := reason
	if reason == "END" {
		if missing == 0 && t.badSeq == 0 && t.corrupt == 0 && senderSpeed >= 0.98*float64(t.rate) && speed >= 0.98*float64(t.rate) {
			status = "PASS"
		} else {
			status = "FAIL"
		}
	}
	row := fmt.Sprintf("%d,%d,%d,%d,%d,%d,%d,%.3f,%.2f,%.2f,%s", t.id, t.rate, t.expected, t.unique, missing, t.badSeq, t.corrupt, elapsed.Seconds(), senderSpeed, speed, status)
	fmt.Println(row)
	if _, err := fmt.Fprintln(out, row); err != nil {
		return err
	}
	return out.Sync()
}

func session(conn net.Conn, out *os.File) error {
	var t *trial
	var h [header]byte
	var body [size]byte
	var orphan uint64
	for {
		// A missing END must never count as a passing trial.
		if t != nil {
			conn.SetReadDeadline(time.Now().Add(10 * time.Second))
		} else {
			conn.SetReadDeadline(time.Time{})
		}
		_, err := io.ReadFull(conn, h[:])
		if err != nil {
			if t != nil {
				if e := t.report("INCOMPLETE", out); e != nil {
					return e
				}
			}
			return err
		}
		kind := le.Uint32(h[4:])
		run, seq := le.Uint64(h[8:]), le.Uint64(h[16:])
		rate, n := le.Uint32(h[24:]), le.Uint32(h[28:])
		if le.Uint32(h[:]) != magic || !(((kind == data || kind == begin) && n == size) || (kind == end && n == 8)) {
			if t != nil {
				if e := t.report("BAD_FRAME", out); e != nil {
					return e
				}
			}
			return fmt.Errorf("unexpected FW header")
		}
		if _, err = io.ReadFull(conn, body[:n]); err != nil {
			if t != nil {
				if e := t.report("INCOMPLETE", out); e != nil {
					return e
				}
			}
			return err
		}
		if kind == begin {
			if t != nil {
				if err := t.report("NO_END", out); err != nil {
					return err
				}
			}
			if seq == 0 || rate == 0 {
				return fmt.Errorf("empty trial")
			}
			t = &trial{id: run, expected: seq, rate: rate, start: time.Now(), pattern: body}
			continue
		}
		if t == nil || t.id != run {
			if orphan != run {
				fmt.Printf("INCOMPLETE run=%d missing BEGIN or wrong run\n", run)
				orphan = run
			}
			continue
		}
		if rate != t.rate {
			t.badSeq++
		}
		if kind == end {
			t.senderElapsed = time.Duration(le.Uint64(body[:8]))
			if seq != t.expected {
				t.badSeq++
			}
			if err := t.report("END", out); err != nil {
				return err
			}
			t = nil
			continue
		}
		// A single TCP stream is ordered. A backwards sequence is an error;
		// counting only increasing in-range numbers prevents duplicates hiding gaps.
		if seq > t.last && seq <= t.expected {
			t.unique++
			t.last = seq
		} else {
			t.badSeq++
		}
		if !bytes.Equal(body[:], t.pattern[:]) {
			t.corrupt++
		}
	}
}

func receiver(args []string) error {
	f := flag.NewFlagSet("receive", flag.ContinueOnError)
	addr := f.String("listen", ":19421", "PC B IPv4:port")
	path := f.String("csv", "results.csv", "append measurement rows to this file")
	if err := f.Parse(args); err != nil {
		return err
	}
	if f.NArg() != 0 {
		return fmt.Errorf("unexpected arguments")
	}
	out, err := os.OpenFile(*path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	defer out.Close()
	info, err := out.Stat()
	if err != nil {
		return err
	}
	if info.Size() == 0 {
		if _, err := fmt.Fprintln(out, columns); err != nil {
			return err
		}
	}
	l, err := net.Listen("tcp4", *addr)
	if err != nil {
		return err
	}
	defer l.Close()
	fmt.Println("LISTEN", l.Addr())
	for {
		c, err := l.Accept()
		if err != nil {
			return err
		}
		fmt.Println("CONNECTED", c.RemoteAddr())
		fmt.Println(columns)
		err = session(c, out)
		c.Close()
		if err != nil && err != io.EOF {
			fmt.Fprintln(os.Stderr, err)
		}
	}
}

func main() {
	var err error
	if len(os.Args) < 2 {
		err = fmt.Errorf("use receive or send")
	} else {
		switch os.Args[1] {
		case "send":
			err = sender(os.Args[2:])
		case "receive":
			err = receiver(os.Args[2:])
		default:
			err = fmt.Errorf("use receive or send")
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
