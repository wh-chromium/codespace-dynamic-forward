package cli

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/wh-chromium/codespace-dynamic-forward/internal/config"
)

const usage = `codespacedf - codespace dynamic port forwarding

Usage: codespacedf <command> [args]

Commands:
  start              probe and take over output ports (bail if unavailable)
  force-start        like start, but kill any process holding a port
  list               list available codespaces
  select <name>      connect a codespace to the local output ports
  reset              disconnect the active codespace
  status             show the active codespace
  show               open the web UI in a browser
  exit               stop the running daemon
`

// Run executes one CLI command and returns a process exit code.
func Run(args []string) int {
	if len(args) < 2 {
		fmt.Print(usage)
		return 2
	}

	path, err := config.Path()
	if err != nil {
		fmt.Println("error:", err)
		return 1
	}
	cfg, err := config.Load(path)
	if err != nil {
		fmt.Println("error:", err)
		return 1
	}
	c := newClient(cfg.WebPort)

	switch args[1] {
	case "start":
		return fail(runDaemon(cfg, false))
	case "force-start":
		return fail(runDaemon(cfg, true))
	case "list":
		return printResult(c.get("/api/list"))
	case "select":
		if len(args) < 3 {
			fmt.Println("usage: codespacedf select <name>")
			return 2
		}
		return printResult(c.selectCodespace(args[2]))
	case "reset":
		return printResult(c.post("/api/reset"))
	case "status":
		return printResult(c.get("/api/status"))
	case "show":
		target := fmt.Sprintf("http://127.0.0.1:%d", cfg.WebPort)
		fmt.Println("opening", target)
		return fail(openBrowser(target))
	case "exit":
		return printResult(c.post("/api/exit"))
	default:
		fmt.Print(usage)
		return 2
	}
}

// printResult pretty-prints a JSON response or reports the error.
func printResult(body string, err error) int {
	if err != nil {
		fmt.Println("error:", err)
		return 1
	}
	var v any
	if json.Unmarshal([]byte(body), &v) == nil {
		pretty, _ := json.MarshalIndent(v, "", "  ")
		fmt.Println(string(pretty))
	} else {
		fmt.Println(strings.TrimSpace(body))
	}
	return 0
}

func fail(err error) int {
	if err != nil {
		fmt.Println("error:", err)
		return 1
	}
	return 0
}
