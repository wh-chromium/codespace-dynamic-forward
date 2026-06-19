// Package gh abstracts the GitHub CLI used to list and forward codespaces.
package gh

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
)

// Info describes a codespace as reported by the GitHub CLI.
type Info struct {
	Name  string `json:"name"`
	State string `json:"state"`
}

// Running reports whether the codespace is up and reachable.
func (i Info) Running() bool { return i.State == "Available" }

// Forwarder is a live remote->local port forward that can be stopped.
type Forwarder interface {
	Stop() error
}

// Provider lists codespaces and forwards their ports to local ports.
type Provider interface {
	List(ctx context.Context) ([]Info, error)
	Forward(ctx context.Context, codespace string, remotePort, localPort int) (Forwarder, error)
}

// CLI is the production Provider backed by the `gh` executable.
type CLI struct{}

// List returns all codespaces visible to the authenticated user.
func (CLI) List(ctx context.Context) ([]Info, error) {
	out, err := exec.CommandContext(ctx, "gh", "codespace", "list", "--json", "name,state").Output()
	if err != nil {
		return nil, fmt.Errorf("gh codespace list: %w", err)
	}
	var infos []Info
	if err := json.Unmarshal(out, &infos); err != nil {
		return nil, err
	}
	return infos, nil
}

// Forward starts `gh codespace ports forward` and returns a handle to stop it.
func (CLI) Forward(ctx context.Context, codespace string, remotePort, localPort int) (Forwarder, error) {
	cmd := exec.CommandContext(ctx, "gh", "codespace", "ports", "forward",
		fmt.Sprintf("%d:%d", remotePort, localPort), "-c", codespace)
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("gh ports forward: %w", err)
	}
	return &processForwarder{cmd: cmd}, nil
}

type processForwarder struct{ cmd *exec.Cmd }

func (p *processForwarder) Stop() error {
	if p.cmd.Process == nil {
		return nil
	}
	return p.cmd.Process.Kill()
}
