package cli

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"

	"github.com/wh-chromium/codespace-dynamic-forward/internal/config"
	"github.com/wh-chromium/codespace-dynamic-forward/internal/engine"
	"github.com/wh-chromium/codespace-dynamic-forward/internal/gh"
	"github.com/wh-chromium/codespace-dynamic-forward/internal/server"
)

// runDaemon probes codespaces, takes over the output ports and serves the UI.
// force kills any process holding an output port instead of bailing.
func runDaemon(cfg config.Config, force bool) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	eng := engine.New(cfg, gh.CLI{})
	defer eng.Close()

	active := cfg.ActiveCodespaces()
	fmt.Println("Active codespaces requiring probing:")
	for _, cs := range active {
		fmt.Printf("  - %s (template %s)\n", cs.Name, cs.Template)
	}

	if err := eng.Probe(ctx, force); err != nil {
		return err
	}

	fmt.Println("Active codespaces running and forwarded:")
	for _, name := range eng.Names() {
		fmt.Printf("  - %s\n", name)
	}

	if err := eng.Listen(active); err != nil {
		return err
	}

	addr := fmt.Sprintf("127.0.0.1:%d", cfg.WebPort)
	srv := server.New(eng, addr)
	fmt.Printf("Web UI on http://%s — select a codespace to connect.\n", addr)

	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		select {
		case <-sig:
		case <-srv.Exited():
		}
		cancel()
		eng.Close()
		os.Exit(0)
	}()

	return srv.ListenAndServe()
}

// openBrowser opens url using $BROWSER, falling back to xdg-open.
func openBrowser(target string) error {
	if b := os.Getenv("BROWSER"); b != "" {
		return exec.Command(b, target).Start()
	}
	return exec.Command("xdg-open", target).Start()
}
