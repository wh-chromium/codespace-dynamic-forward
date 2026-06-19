// Package cli wires the command-line interface to the engine and HTTP API.
package cli

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// client talks to a running daemon over its local HTTP API.
type client struct{ base string }

func newClient(webPort int) client {
	return client{base: fmt.Sprintf("http://127.0.0.1:%d", webPort)}
}

func (c client) get(path string) (string, error) {
	return c.do(http.MethodGet, path)
}

func (c client) post(path string) (string, error) {
	return c.do(http.MethodPost, path)
}

func (c client) do(method, path string) (string, error) {
	req, err := http.NewRequestWithContext(context.Background(), method, c.base+path, nil)
	if err != nil {
		return "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("daemon not reachable on %s (is it started?): %w", c.base, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("%s", body)
	}
	return string(body), nil
}

func (c client) selectCodespace(name string) (string, error) {
	return c.post("/api/select?name=" + url.QueryEscape(name))
}
