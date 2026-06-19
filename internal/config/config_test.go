package config

import (
	"path/filepath"
	"testing"
)

func TestPortMappingLocal(t *testing.T) {
	if got := (PortMapping{CodespacePort: 8080}).Local(); got != 8080 {
		t.Fatalf("default local = %d, want 8080", got)
	}
	if got := (PortMapping{CodespacePort: 443, LocalPort: 9443}).Local(); got != 9443 {
		t.Fatalf("explicit local = %d, want 9443", got)
	}
}

func TestDefaultTemplate(t *testing.T) {
	cfg := Default()
	tpl, ok := cfg.Template("default")
	if !ok {
		t.Fatal("default template missing")
	}
	if len(tpl.Ports) != 1 || tpl.Ports[0].CodespacePort != 8080 {
		t.Fatalf("unexpected default ports: %+v", tpl.Ports)
	}
}

func TestActiveCodespaces(t *testing.T) {
	cfg := Config{Codespaces: []Codespace{
		{Name: "a", Active: true},
		{Name: "b", Active: false},
		{Name: "c", Active: true},
	}}
	active := cfg.ActiveCodespaces()
	if len(active) != 2 || active[0].Name != "a" || active[1].Name != "c" {
		t.Fatalf("unexpected active set: %+v", active)
	}
}

func TestLoadSaveRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)

	// Missing file creates a default.
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.WebPort != Default().WebPort {
		t.Fatalf("web port = %d, want default", cfg.WebPort)
	}

	cfg.Codespaces = append(cfg.Codespaces, Codespace{Name: "x", Template: "default", Active: true})
	if err := Save(path, cfg); err != nil {
		t.Fatalf("save: %v", err)
	}
	reloaded, err := Load(path)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if len(reloaded.Codespaces) != 1 || reloaded.Codespaces[0].Name != "x" {
		t.Fatalf("round trip lost data: %+v", reloaded.Codespaces)
	}
}
