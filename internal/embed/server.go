package embed

import (
	"context"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"go.uber.org/fx"
)

// OSTFiles carries the embedded intermission tracks (the root "ost" folder).
type OSTFiles struct{ FS fs.FS }

type Server struct {
	mu   sync.RWMutex
	ln   net.Listener
	srv  *http.Server
	base string
	ost  fs.FS
}

func NewServer(ost OSTFiles) *Server { return &Server{ost: ost.FS} }

func (s *Server) BaseURL() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.base
}

func (s *Server) start() error {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("embed listen: %w", err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/embed", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(embedHTML))
	})
	if s.ost != nil {
		mux.Handle("/ost/", http.StripPrefix("/ost/", http.FileServer(http.FS(s.ost))))
	}
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}

	// YouTube trusts "localhost" as an embedding origin but rejects "127.0.0.1"
	// for restricted content (error 150), so advertise the localhost hostname.
	port := ln.Addr().(*net.TCPAddr).Port
	s.mu.Lock()
	s.ln = ln
	s.srv = srv
	s.base = fmt.Sprintf("http://localhost:%d", port)
	s.mu.Unlock()

	go func() { _ = srv.Serve(ln) }()
	return nil
}

// Tracks lists the embedded OST filenames. Exposed to the frontend via a Wails
// binding so the list can be read same-origin (no CORS), unlike a cross-origin
// fetch to this loopback server.
func (s *Server) Tracks() []string {
	names := []string{}
	if s.ost != nil {
		if entries, err := fs.ReadDir(s.ost, "."); err == nil {
			for _, e := range entries {
				if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".mp3") {
					names = append(names, e.Name())
				}
			}
		}
	}
	return names
}

func (s *Server) stop(ctx context.Context) error {
	s.mu.RLock()
	srv := s.srv
	s.mu.RUnlock()
	if srv == nil {
		return nil
	}
	return srv.Shutdown(ctx)
}

var Module = fx.Module(
	"embed",
	fx.Provide(NewServer),
	fx.Invoke(func(lc fx.Lifecycle, s *Server) {
		lc.Append(fx.Hook{
			OnStart: func(context.Context) error { return s.start() },
			OnStop:  s.stop,
		})
	}),
)
