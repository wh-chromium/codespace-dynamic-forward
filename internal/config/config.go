// Package config defines the persisted engine model: templates and codespaces.
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// FileName is the config file stored next to the executable.
const FileName = "codespacedf-config.json"

// PortMapping maps a remote codespace port to a local output port.
// When LocalPort is 0 the local port equals the codespace port.
type PortMapping struct {
	CodespacePort int `json:"codespace_port"`
	LocalPort     int `json:"local_port,omitempty"`
}

// Local returns the effective local output port for this mapping.
func (p PortMapping) Local() int {
	if p.LocalPort == 0 {
		return p.CodespacePort
	}
	return p.LocalPort
}

// Template is a named set of port mappings shared by codespaces.
type Template struct {
	Name  string        `json:"name"`
	Ports []PortMapping `json:"ports"`
}

// Codespace binds a codespace name to a template and an active flag.
type Codespace struct {
	Name     string `json:"name"`
	Template string `json:"template"`
	Active   bool   `json:"active"`
}

// Config is the full persisted state. Only one template is supported today.
type Config struct {
	Templates  []Template  `json:"templates"`
	Codespaces []Codespace `json:"codespaces"`
	WebPort    int         `json:"web_port"`
}

// Default returns a config with the default 8080 template.
func Default() Config {
	return Config{
		Templates:  []Template{{Name: "default", Ports: []PortMapping{{CodespacePort: 8080}}}},
		Codespaces: []Codespace{},
		WebPort:    7070,
	}
}

// Template looks up a template by name.
func (c Config) Template(name string) (Template, bool) {
	for _, t := range c.Templates {
		if t.Name == name {
			return t, true
		}
	}
	return Template{}, false
}

// ActiveCodespaces returns codespaces marked active.
func (c Config) ActiveCodespaces() []Codespace {
	var out []Codespace
	for _, cs := range c.Codespaces {
		if cs.Active {
			out = append(out, cs)
		}
	}
	return out
}

// Path returns the config path next to the running executable.
func Path() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(exe), FileName), nil
}

// Load reads config from path, creating a default file when absent.
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		cfg := Default()
		return cfg, Save(path, cfg)
	}
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Save writes config to path as indented JSON.
func Save(path string, cfg Config) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
