package engine

import (
	"context"
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/wh-chromium/codespace-dynamic-forward/internal/config"
	"github.com/wh-chromium/codespace-dynamic-forward/internal/gh"
	"github.com/wh-chromium/codespace-dynamic-forward/internal/portutil"
)

// fakeProvider stands in for the GitHub CLI: Forward starts a local echo
// server on the proxy port, simulating a tunnelled codespace service.
type fakeProvider struct{ reply string }

func (f fakeProvider) List(context.Context) ([]gh.Info, error) {
	return []gh.Info{{Name: "cs1", State: "Available"}}, nil
}

func (f fakeProvider) Forward(_ context.Context, _ string, _, localPort int) (gh.Forwarder, error) {
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", localPort))
	if err != nil {
		return nil, err
	}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				io.WriteString(c, f.reply)
				io.Copy(io.Discard, c)
			}(c)
		}
	}()
	return fakeForwarder{ln}, nil
}

type fakeForwarder struct{ ln net.Listener }

func (f fakeForwarder) Stop() error { return f.ln.Close() }

func newTestEngine(t *testing.T) (*Engine, int) {
	t.Helper()
	out, err := portutil.Free()
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		Templates:  []config.Template{{Name: "default", Ports: []config.PortMapping{{CodespacePort: 8080, LocalPort: out}}}},
		Codespaces: []config.Codespace{{Name: "cs1", Template: "default", Active: true}},
	}
	eng := New(cfg, fakeProvider{reply: "PONG"})
	if err := eng.Probe(context.Background(), false); err != nil {
		t.Fatalf("probe: %v", err)
	}
	if err := eng.Listen(cfg.ActiveCodespaces()); err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(eng.Close)
	return eng, out
}

func dialRead(t *testing.T, port int) string {
	t.Helper()
	var conn net.Conn
	var err error
	for i := 0; i < 50; i++ {
		conn, err = net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", port))
		if err == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()
	conn.SetReadDeadline(time.Now().Add(time.Second))
	buf := make([]byte, 256)
	n, _ := conn.Read(buf)
	return string(buf[:n])
}

func TestRoutingReturns404WhenIdle(t *testing.T) {
	_, out := newTestEngine(t)
	if got := dialRead(t, out); !strings.Contains(got, "404") {
		t.Fatalf("idle response = %q, want 404", got)
	}
}

func TestSelectRoutesToCodespace(t *testing.T) {
	eng, out := newTestEngine(t)
	if err := eng.Select("cs1"); err != nil {
		t.Fatalf("select: %v", err)
	}
	if got := dialRead(t, out); !strings.Contains(got, "PONG") {
		t.Fatalf("selected response = %q, want PONG", got)
	}

	status := eng.Status()
	if status.Selected != "cs1" || len(status.Codespaces) != 1 {
		t.Fatalf("unexpected status: %+v", status)
	}
	if status.Codespaces[0].Ports[0].Total.BytesIn == 0 {
		t.Fatal("expected non-zero bytes in after routing")
	}
}

func TestResetStopsRouting(t *testing.T) {
	eng, out := newTestEngine(t)
	if err := eng.Select("cs1"); err != nil {
		t.Fatal(err)
	}
	eng.Reset()
	if got := dialRead(t, out); !strings.Contains(got, "404") {
		t.Fatalf("after reset = %q, want 404", got)
	}
}

func TestSelectUnknownFails(t *testing.T) {
	eng, _ := newTestEngine(t)
	if err := eng.Select("ghost"); err == nil {
		t.Fatal("expected error selecting unknown codespace")
	}
}
