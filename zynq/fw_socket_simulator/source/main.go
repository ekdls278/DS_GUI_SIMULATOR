package main

import (
	"bytes"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"time"
)

//go:embed web/*
var files embed.FS

type request struct {
	ID     int
	IDs    []int
	Action string
	Config Config
}

func run() error {
	m := newModel()
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer l.Close()
	host := l.Addr().String()
	origin := "http://" + host
	key := make([]byte, 24)
	if _, err = rand.Read(key); err != nil {
		return err
	}
	token := hex.EncodeToString(key)
	root, _ := fs.Sub(files, "web")
	assets := http.FileServer(http.FS(root))
	page, err := files.ReadFile("web/index.html")
	if err != nil {
		return err
	}
	page = bytes.ReplaceAll(page, []byte("__TOKEN__"), []byte(token))
	quit := make(chan struct{}, 1)
	mux := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host {
			http.Error(w, "invalid host", 403)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; frame-ancestors 'none'; object-src 'none'; base-uri 'none'; style-src 'self'")
		w.Header().Set("Cache-Control", "no-store")
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(page)
		case "/ui.css", "/ui.js":
			assets.ServeHTTP(w, r)
		case "/api":
			if r.Header.Get("X-Simulator-Key") != token || r.Header.Get("Origin") != "" && r.Header.Get("Origin") != origin {
				http.Error(w, "invalid request", 403)
				return
			}
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			if r.Method == "GET" {
				m.mu.Lock()
				defer m.mu.Unlock()
				json.NewEncoder(w).Encode(map[string]any{"sockets": m.viewsLocked(), "history": m.history, "events": m.events, "results": m.results})
				return
			}
			if r.Method != "POST" {
				http.Error(w, "method", 405)
				return
			}
			var q request
			if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256*1024)).Decode(&q); err != nil {
				http.Error(w, "잘못된 요청 또는 파일 크기 초과", 400)
				return
			}
			var err error
			var value any = true
			switch q.Action {
			case "save":
				value, err = m.put(q.ID, q.Config)
			case "config":
				m.mu.Lock()
				e := m.sockets[q.ID]
				if e != nil {
					value = e.cfg
				} else {
					err = fmt.Errorf("소켓을 찾을 수 없습니다")
				}
				m.mu.Unlock()
			case "start":
				err = m.start(q.ID)
			case "send":
				if q.IDs == nil {
					q.IDs = []int{q.ID}
				}
				err = m.send(q.IDs)
			case "stop":
				err = m.stop(q.ID, false)
			case "delete":
				err = m.stop(q.ID, true)
			case "quit":
				select {
				case quit <- struct{}{}:
				default:
				}
			default:
				err = fmt.Errorf("알 수 없는 요청")
			}
			if err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			json.NewEncoder(w).Encode(value)
		default:
			http.NotFound(w, r)
		}
	})
	srv := http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	fail := make(chan error, 1)
	go func() { fail <- srv.Serve(l) }()
	fmt.Println(origin)
	if len(os.Args) < 2 || os.Args[1] != "--no-browser" {
		if err := openBrowser(origin); err != nil {
			notify("브라우저에서 다음 주소를 여세요.\n" + origin)
		}
	}
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	last := time.Now()
	for {
		select {
		case t := <-tick.C:
			m.sample(t, t.Sub(last).Seconds())
			last = t
		case <-quit:
			m.mu.Lock()
			for _, e := range m.sockets {
				m.closeLocked(e)
			}
			m.mu.Unlock()
			// Let the shutdown response reach the browser before closing its connection.
			time.Sleep(150 * time.Millisecond)
			return srv.Close()
		case err := <-fail:
			return err
		}
	}
}
func main() {
	if err := run(); err != nil {
		notify(err.Error())
		os.Exit(1)
	}
}
