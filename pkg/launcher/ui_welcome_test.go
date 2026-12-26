package launcher_test

import (
	"path/filepath"
	"testing"

	"github.com/nsgo-dev/nsgo-launcher/pkg/launcher"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestWelcomeGuidesNewUserToFirstProject(t *testing.T) {
	tc := launcher.GoToolchain{MinVersion: "1.27.5", DownloadURL: "https://go.dev/dl/"}
	var opened string
	l := launcher.New(launcher.Options{
		ConfigPath: filepath.Join(t.TempDir(), "launcher.yaml"),
		Hooks: launcher.Hooks{
			DetectGo:        func() launcher.GoToolchain { return tc },
			OpenURL:         func(u string) error { opened = u; return nil },
			DiscoverEngines: func(string, []string) (launcher.EngineDiscovery, error) { return launcher.EngineDiscovery{}, nil },
		},
	})
	if l.Mode() != launcher.ModeApp {
		t.Fatalf("a new user starts in mode %q, want app", l.Mode())
	}
	l.CheckGoToolchain()

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return launcher.LauncherView(cx, l)
	}, nsgotest.Size(1440, 900))
	app.Settle()
	if !app.Exists("id:home-empty-state") || !app.Exists("id:launcher-titlebar") {
		t.Fatal("expected the welcome page under the title bar")
	}
	saveShot(t, app, "welcome-01-app-no-go")
	app.Press("id:welcome-go-download")
	if opened != tc.DownloadURL {
		t.Fatalf("Download Go opened %q, want %q", opened, tc.DownloadURL)
	}

	tc = launcher.GoToolchain{Found: true, Version: "1.27.5", MinVersion: "1.27.5"}
	app.Press("id:welcome-go-check")
	app.Settle()
	l.ClearToast()
	app.Settle()
	if app.Exists("id:welcome-go-download") {
		t.Fatal("expected the Go step to be done once Go is found")
	}
	saveShot(t, app, "welcome-02-app")

	app.Press("id:welcome-choose-game")
	app.Settle()
	if l.Mode() != launcher.ModeGame || !app.Exists("id:welcome-template-platformer2d") {
		t.Fatal("expected choosing a game to switch modes and offer game templates")
	}
	saveShot(t, app, "welcome-03-game")
	l.SetTheme(launcher.ThemeLight)
	app.Settle()
	saveShot(t, app, "welcome-04-game-light")

	app.Press("id:welcome-template-platformer2d")
	app.Settle()
	if !app.Exists("id:modal-new-project") {
		t.Fatal("expected a template to open the New Project dialog")
	}
}

func TestWelcomeSmallWindow(t *testing.T) {
	l := launcher.New(launcher.Options{ConfigPath: filepath.Join(t.TempDir(), "launcher.yaml")})
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return launcher.LauncherView(cx, l)
	}, nsgotest.Size(960, 620))
	app.Settle()
	saveShot(t, app, "welcome-05-small")
}

func TestNewUserKeepsRequestedGameView(t *testing.T) {
	l := launcher.New(launcher.Options{ConfigPath: filepath.Join(t.TempDir(), "launcher.yaml"), StartView: launcher.ViewDemos})
	if l.View() != launcher.ViewDemos || l.Mode() != launcher.ModeGame {
		t.Fatalf("opened %q in mode %q, want demos in game", l.View(), l.Mode())
	}
}
