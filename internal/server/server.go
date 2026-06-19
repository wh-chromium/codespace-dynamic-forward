// Package server exposes the engine over HTTP for the web UI and CLI clients.
package server

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/wh-chromium/codespace-dynamic-forward/internal/engine"
)

//go:embed static/*
var static embed.FS

// Server wraps the engine with an HTTP API and the static web UI.
type Server struct {
	engine *engine.Engine
	http   *http.Server
	exit   chan struct{}
}

// New builds a Server bound to addr (host:port) for the given engine.
func New(eng *engine.Engine, addr string) *Server {
	s := &Server{engine: eng, exit: make(chan struct{})}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/status", s.handleStatus)
	mux.HandleFunc("/api/select", s.handleSelect)
	mux.HandleFunc("/api/reset", s.handleReset)
	mux.HandleFunc("/api/list", s.handleList)
	mux.HandleFunc("/api/exit", s.handleExit)
	mux.Handle("/", http.FileServer(http.FS(static)))
	mux.HandleFunc("/index.html", s.serveIndex)
	mux.HandleFunc("/{$}", s.serveIndex)
	s.http = &http.Server{Addr: addr, Handler: mux}
	return s
}

func (s *Server) serveIndex(w http.ResponseWriter, r *http.Request) {
	http.ServeFileFS(w, r, static, "static/index.html")
}

func (s *Server) handleStatus(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, s.engine.Status())
}

func (s *Server) handleList(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, s.engine.Names())
}

func (s *Server) handleSelect(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if err := s.engine.Select(name); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, map[string]string{"selected": name})
}

func (s *Server) handleReset(w http.ResponseWriter, _ *http.Request) {
	s.engine.Reset()
	writeJSON(w, map[string]string{"selected": ""})
}

func (s *Server) handleExit(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, map[string]string{"status": "exiting"})
	close(s.exit)
}

// ListenAndServe serves until the process exits or /api/exit is called.
func (s *Server) ListenAndServe() error {
	go func() {
		<-s.exit
		_ = s.http.Shutdown(context.Background())
	}()
	if err := s.http.ListenAndServe(); err != http.ErrServerClosed {
		return err
	}
	return nil
}

// Exited returns a channel closed when /api/exit is invoked.
func (s *Server) Exited() <-chan struct{} { return s.exit }

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		http.Error(w, fmt.Sprintf("encode: %v", err), http.StatusInternalServerError)
	}
}
