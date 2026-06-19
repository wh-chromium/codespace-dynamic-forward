// Command codespacedf routes codespace port forwarding through local proxies
// so that many codespaces can share the same set of local output ports.
package main

import (
	"os"

	"github.com/wh-chromium/codespace-dynamic-forward/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args))
}
