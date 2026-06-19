// Status snapshots for the web UI and the status command.
package engine

import "github.com/wh-chromium/codespace-dynamic-forward/internal/stats"

// PortStatus reports counters for one codespace port.
type PortStatus struct {
	RemotePort int            `json:"remote_port"`
	LocalPort  int            `json:"local_port"`
	Total      stats.Sample   `json:"total"`
	Window     []stats.Sample `json:"window"` // 60 per-second samples
}

// CodespaceStatus reports one codespace and its ports.
type CodespaceStatus struct {
	Name     string       `json:"name"`
	Color    int          `json:"color"` // stable index for UI coloring
	Selected bool         `json:"selected"`
	Ports    []PortStatus `json:"ports"`
}

// Status is the full engine snapshot served to clients.
type Status struct {
	Selected   string            `json:"selected"`
	Codespaces []CodespaceStatus `json:"codespaces"`
}

// Status builds a snapshot of every codespace and its live counters.
func (e *Engine) Status() Status {
	e.mu.RLock()
	defer e.mu.RUnlock()

	out := Status{Selected: e.selected}
	for i, name := range e.order {
		state := e.codespaces[name]
		if state == nil {
			continue
		}
		cs := CodespaceStatus{Name: name, Color: i, Selected: name == e.selected}
		for _, r := range state.Routes {
			cs.Ports = append(cs.Ports, PortStatus{
				RemotePort: r.RemotePort,
				LocalPort:  r.LocalPort,
				Total:      r.Meter.Total(),
				Window:     r.Meter.Window(),
			})
		}
		out.Codespaces = append(out.Codespaces, cs)
	}
	return out
}

// Names returns the available codespace names in stable order.
func (e *Engine) Names() []string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return append([]string(nil), e.order...)
}
