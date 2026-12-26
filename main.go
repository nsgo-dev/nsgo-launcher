// Command nsgo-launcher is the NSGo Launcher desktop application. Launched with no arguments, such as by double-clicking the packaged app, it opens on the project workspace.
package main

import (
	"os"

	"github.com/nsgo-dev/nsgo-launcher/internal/cli"
	_ "github.com/nsgo-dev/nsgo-launcher/internal/locales"
	"github.com/nsgo-dev/nsgo-launcher/pkg/launcher"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stderr, launcher.Show))
}
