// Package cli parses the launcher's command line, wires project creation to the Go and game tools and opens the window.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/nsgo-dev/nsgo-launcher/internal/gotoolchain"
	"github.com/nsgo-dev/nsgo-launcher/pkg/launcher"
)

const viewNames = "home, engine, kiln, demos, templates, docs, library, profile, plugins, or settings"

// Run opens the launcher args describe with show, which returns once the window closes, and returns the exit code: 0 on success or help asked for, 2 when it is called wrongly.
func Run(args []string, stderr io.Writer, show func(*launcher.Launcher)) int {
	fs := flag.NewFlagSet("nsgo-launcher", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprint(stderr, "usage: nsgo-launcher [flags]\n\nFlags:\n")
		fs.PrintDefaults()
	}
	view := fs.String("view", "", "initial view: "+viewNames)
	config := fs.String("config", "", "path to launcher.yaml configuration file (defaults to the OS user config directory)")
	docs := fs.String("docs", "", "optional docs directory containing en/ and zh/ Markdown pages for live offline reading")
	pluginsDir := fs.String("plugins-dir", "", "optional directory scanned for local launcher-plugin.yaml or plugin.yaml plugins")
	game := fs.String("game", "", "path to the game executable run for game projects (defaults to the project's own game tool, then game on PATH, then go run)")
	if err := fs.Parse(withoutFinderFlag(args)); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	usageError := func(format string, a ...any) int {
		fmt.Fprintf(stderr, "nsgo-launcher: "+format+"\n", a...)
		return 2
	}
	if fs.NArg() > 0 {
		return usageError("takes no positional arguments, got %d", fs.NArg())
	}
	startView := launcher.View(strings.TrimSpace(*view))
	if startView != "" && !startView.Valid() {
		return usageError("unknown -view %q (expected %s)", *view, viewNames)
	}
	gameBin := strings.TrimSpace(*game)
	if gameBin != "" {
		if info, err := os.Stat(gameBin); err != nil || info.IsDir() {
			return usageError("-game %q is not an executable file", gameBin)
		}
	}
	// Opened from Finder, the Dock or a desktop launcher, the app inherits a minimal PATH without the user's go, git or gh, and every engine, SDK and project action runs them by name.
	gotoolchain.EnsureProcessPATH()

	configPath := strings.TrimSpace(*config)
	if configPath == "" {
		if p, err := launcher.DefaultConfigPath(); err == nil {
			configPath = p
		}
	}
	docsDir := strings.TrimSpace(*docs)
	if docsDir == "" {
		docsDir = gameDocsDir()
	}
	repoDir, _ := os.Getwd()
	show(launcher.New(launcher.Options{
		StartView:  startView,
		ConfigPath: configPath,
		DocsDir:    docsDir,
		RepoDir:    repoDir,
		GameBinary: gameBin,
		PluginsDir: strings.TrimSpace(*pluginsDir),
		Hooks:      projectHooks(gameBin, runCommand),
	}))
	return 0
}

// withoutFinderFlag drops the -psn_* flag macOS Finder passes to an app it opens.
func withoutFinderFlag(args []string) []string {
	out := make([]string, 0, len(args))
	for _, a := range args {
		if !strings.HasPrefix(a, "-psn_") {
			out = append(out, a)
		}
	}
	return out
}

// gameDocsDir returns docs/public when the working directory is an nsgo-game checkout, whose pages the Docs view reads, else "". Other repositories, this one included, keep pages of their own there.
func gameDocsDir() string {
	dir := filepath.Join("docs", "public")
	if _, err := os.Stat(filepath.Join(dir, "en", "getting-started.md")); err != nil {
		return ""
	}
	return dir
}
