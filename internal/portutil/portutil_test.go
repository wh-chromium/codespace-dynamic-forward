package portutil

import (
	"fmt"
	"net"
	"testing"
)

func TestFreeReturnsUsablePort(t *testing.T) {
	port, err := Free()
	if err != nil {
		t.Fatalf("free: %v", err)
	}
	if port <= 0 || port > 65535 {
		t.Fatalf("invalid port %d", port)
	}
	if !IsFree(port) {
		t.Fatalf("port %d reported in use right after release", port)
	}
}

func TestIsFreeDetectsBoundPort(t *testing.T) {
	port, err := Free()
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		t.Fatalf("bind: %v", err)
	}
	defer ln.Close()
	if IsFree(port) {
		t.Fatalf("port %d reported free while bound", port)
	}
}

func TestKillRejectsInvalidPID(t *testing.T) {
	if err := Kill(0); err == nil {
		t.Fatal("expected error for pid 0")
	}
}
