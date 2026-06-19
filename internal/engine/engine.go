// Package engine probes codespaces, owns the local output ports, and routes
// traffic from the selected codespace's proxy ports to those output ports.
package engine

import (
	"context"
	"fmt"
	"io"
	"net"
	"sync"

	"github.com/wh-chromium/codespace-dynamic-forward/internal/config"
	"github.com/wh-chromium/codespace-dynamic-forward/internal/gh"
	"github.com/wh-chromium/codespace-dynamic-forward/internal/portutil"
	"github.com/wh-chromium/codespace-dynamic-forward/internal/stats"
)

// http404 is returned on an output port when no codespace is connected.
const http404 = "HTTP/1.1 404 Not Found\r\nContent-Length: 0\r\nConnection: close\r\n\r\n"

// route is a single template port for one codespace.
type route struct {
	RemotePort int
	LocalPort  int
	ProxyPort  int // local port gh forwards the remote port to
	Meter      *stats.Meter
}

// csState holds the live forwarding state for one codespace.
type csState struct {
	Name       string
	Template   string
	Routes     []*route
	forwarders []gh.Forwarder
}

// Engine coordinates probing, forwarding, routing and selection.
type Engine struct {
	mu         sync.RWMutex
	cfg        config.Config
	provider   gh.Provider
	selected   string
	order      []string // stable codespace order for stable colors
	codespaces map[string]*csState
	listeners  []net.Listener
}

// New creates an Engine for the given config and codespace provider.
func New(cfg config.Config, provider gh.Provider) *Engine {
	return &Engine{
		cfg:        cfg,
		provider:   provider,
		codespaces: map[string]*csState{},
	}
}

// Probe validates that active codespaces are running and their output ports
// are free, then starts a gh forward for every remote port. With force=true it
// kills any process already holding an output port instead of failing.
func (e *Engine) Probe(ctx context.Context, force bool) error {
	active := e.cfg.ActiveCodespaces()
	if len(active) == 0 {
		return fmt.Errorf("no active codespaces in config")
	}

	infos, err := e.provider.List(ctx)
	if err != nil {
		return err
	}
	running := map[string]bool{}
	for _, i := range infos {
		if i.Running() {
			running[i.Name] = true
		}
	}

	if err := e.freeOutputPorts(active, force); err != nil {
		return err
	}

	for _, cs := range active {
		if !running[cs.Name] {
			return fmt.Errorf("codespace %q is not running", cs.Name)
		}
		if err := e.forwardCodespace(ctx, cs); err != nil {
			return err
		}
	}
	return nil
}

// freeOutputPorts ensures every local output port is bindable.
func (e *Engine) freeOutputPorts(active []config.Codespace, force bool) error {
	for _, port := range e.outputPorts(active) {
		if portutil.IsFree(port) {
			continue
		}
		if !force {
			return fmt.Errorf("output port %d is in use (use force-start to reclaim)", port)
		}
		pid := portutil.Holder(port)
		if pid == 0 {
			return fmt.Errorf("output port %d is in use and holder is unknown", port)
		}
		if err := portutil.Kill(pid); err != nil {
			return fmt.Errorf("kill pid %d on port %d: %w", pid, port, err)
		}
	}
	return nil
}

// outputPorts returns the unique local output ports across active codespaces.
func (e *Engine) outputPorts(active []config.Codespace) []int {
	seen := map[int]bool{}
	var ports []int
	for _, cs := range active {
		t, ok := e.cfg.Template(cs.Template)
		if !ok {
			continue
		}
		for _, p := range t.Ports {
			if !seen[p.Local()] {
				seen[p.Local()] = true
				ports = append(ports, p.Local())
			}
		}
	}
	return ports
}

// forwardCodespace assigns a proxy port per remote port and starts forwarding.
func (e *Engine) forwardCodespace(ctx context.Context, cs config.Codespace) error {
	t, ok := e.cfg.Template(cs.Template)
	if !ok {
		return fmt.Errorf("template %q not found", cs.Template)
	}
	state := &csState{Name: cs.Name, Template: cs.Template}
	for _, p := range t.Ports {
		proxyPort, err := portutil.Free()
		if err != nil {
			return err
		}
		fwd, err := e.provider.Forward(ctx, cs.Name, p.CodespacePort, proxyPort)
		if err != nil {
			return err
		}
		state.forwarders = append(state.forwarders, fwd)
		state.Routes = append(state.Routes, &route{
			RemotePort: p.CodespacePort,
			LocalPort:  p.Local(),
			ProxyPort:  proxyPort,
			Meter:      stats.NewMeter(),
		})
	}
	e.mu.Lock()
	e.codespaces[cs.Name] = state
	e.order = append(e.order, cs.Name)
	e.mu.Unlock()
	return nil
}

// Listen binds every output port and serves them until the listeners close.
func (e *Engine) Listen(active []config.Codespace) error {
	for _, port := range e.outputPorts(active) {
		ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
		if err != nil {
			return err
		}
		e.mu.Lock()
		e.listeners = append(e.listeners, ln)
		e.mu.Unlock()
		go e.acceptLoop(ln, port)
	}
	return nil
}

// acceptLoop dispatches each connection on an output port to the router.
func (e *Engine) acceptLoop(ln net.Listener, localPort int) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		go e.handle(conn, localPort)
	}
}

// handle routes one connection to the selected codespace's proxy port.
func (e *Engine) handle(conn net.Conn, localPort int) {
	defer conn.Close()
	r := e.routeFor(localPort)
	if r == nil {
		_, _ = io.WriteString(conn, http404)
		return
	}
	upstream, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", r.ProxyPort))
	if err != nil {
		_, _ = io.WriteString(conn, http404)
		return
	}
	defer upstream.Close()

	done := make(chan struct{}, 2)
	go pipe(upstream, conn, r.Meter.AddOut, done) // client -> codespace
	go pipe(conn, upstream, r.Meter.AddIn, done)  // codespace -> client
	<-done
}

// routeFor returns the selected codespace's route for a local output port.
func (e *Engine) routeFor(localPort int) *route {
	e.mu.RLock()
	defer e.mu.RUnlock()
	state := e.codespaces[e.selected]
	if state == nil {
		return nil
	}
	for _, r := range state.Routes {
		if r.LocalPort == localPort {
			return r
		}
	}
	return nil
}

// pipe copies src into dst, recording each chunk's byte count.
func pipe(dst io.Writer, src io.Reader, record func(int), done chan<- struct{}) {
	buf := make([]byte, 32*1024)
	for {
		n, err := src.Read(buf)
		if n > 0 {
			if _, werr := dst.Write(buf[:n]); werr != nil {
				break
			}
			record(n)
		}
		if err != nil {
			break
		}
	}
	done <- struct{}{}
}

// Select makes a codespace the active routing target.
func (e *Engine) Select(name string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if _, ok := e.codespaces[name]; !ok {
		return fmt.Errorf("codespace %q is not available", name)
	}
	e.selected = name
	return nil
}

// Reset disconnects the active codespace; output ports then return 404.
func (e *Engine) Reset() {
	e.mu.Lock()
	e.selected = ""
	e.mu.Unlock()
}

// Selected returns the active codespace name, empty when none.
func (e *Engine) Selected() string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.selected
}

// Close stops all listeners and forwards.
func (e *Engine) Close() {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, ln := range e.listeners {
		_ = ln.Close()
	}
	for _, state := range e.codespaces {
		for _, fwd := range state.forwarders {
			_ = fwd.Stop()
		}
	}
}
