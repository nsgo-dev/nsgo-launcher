package launcher_test

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo-launcher/pkg/launcher"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// NSGo hands the native views of a Dynamic on to the ones it builds next, with their scroll offset and focus, so content that is switched needs an identity of its own.

func startIdentityApp(t *testing.T, l *launcher.Launcher) *nsgotest.App {
	t.Helper()
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return launcher.LauncherView(cx, l)
	}, nsgotest.Size(1440, 900), nsgotest.Environment(core.Environment{
		OS:    core.OSMacOS,
		Idiom: core.IdiomDesktop,
		Dark:  true,
	}))
	app.Settle()
	return app
}

func scrollOffset(app *nsgotest.App, selector string) core.Points {
	v := app.Find(selector)
	for v != nil && v.Kind != nsgotest.KindScroll {
		v = v.Parent
	}
	if v == nil {
		return -1
	}
	return v.Offset.Y
}

func TestKilnInspectorOpensAnotherNodeAtTheTop(t *testing.T) {
	l := launcher.New(launcher.Options{SeedDefaults: true})
	l.Navigate(launcher.ViewKiln)
	app := startIdentityApp(t, l)
	nodes := l.Kiln().Nodes
	l.SelectKilnNode(nodes[1].ID)
	app.Settle()
	app.Scroll("id:kiln-mat-name", 100)
	if scrollOffset(app, "id:kiln-mat-name") <= 0 {
		t.Fatal("the inspector did not scroll")
	}
	l.SelectKilnNode(nodes[2].ID)
	app.Settle()
	if got := scrollOffset(app, "id:kiln-mat-name"); got != 0 {
		t.Fatalf("the next node's inspector opened scrolled to %v", got)
	}
}

func TestRemovingASourceDoesNotFocusTheNextRemoveButton(t *testing.T) {
	l := launcher.New(launcher.Options{Hooks: launcher.Hooks{
		LoadMarketplace: func(in []launcher.MarketplaceSourceInput) ([]launcher.MarketplaceSourceStatus, []launcher.MarketplaceItem) {
			var out []launcher.MarketplaceSourceStatus
			for _, s := range in {
				out = append(out, launcher.MarketplaceSourceStatus{Location: s.Location, ConfigKey: s.Location, Label: s.Label, Custom: s.Custom})
			}
			return out, nil
		},
	}})
	sources := []string{"https://one.example/index.yaml", "https://two.example/index.yaml"}
	for _, src := range sources {
		if err := l.AddMarketplaceSource(src); err != nil {
			t.Fatal(err)
		}
	}
	l.SetMode(launcher.ModeGame)
	l.Navigate(launcher.ViewPlugins)
	l.SetPluginsTab("marketplace")
	l.ToggleMarketplaceSources()
	app := startIdentityApp(t, l)

	app.Focus("id:market-src-rm-" + sources[0])
	app.Key("enter")
	app.Settle()
	if app.Exists("id:market-src-rm-" + sources[0]) {
		t.Fatal("Enter did not remove the focused source")
	}
	next := app.Find("id:market-src-rm-" + sources[1])
	if next.Focused {
		t.Fatal("the focus moved to the next source's Remove button")
	}
}

func TestCodeSamplesIndentWithSpacesAndCopyTabs(t *testing.T) {
	var copied string
	l := launcher.New(launcher.Options{SeedDefaults: true, Hooks: launcher.Hooks{
		CopyClipboard: func(text string) error { copied = text; return nil },
	}})
	l.SetMode(launcher.ModeApp)
	l.Navigate(launcher.ViewDocs)
	app := startIdentityApp(t, l)
	for _, doc := range l.ModeDocArticles() {
		if !strings.Contains(doc.Code, "\t") {
			continue
		}
		l.SelectModeDoc(doc.ID)
		app.Settle()
		if !app.Exists(strings.ReplaceAll(doc.Code, "\t", "    ")) {
			t.Fatalf("%s does not show its sample indented with spaces", doc.ID)
		}
		app.Press("id:doc-copy-other")
		if copied != doc.Code {
			t.Fatalf("copied %q, want %q", copied, doc.Code)
		}
		app.Screenshot("docs/code-sample")
		return
	}
	t.Fatal("no sample has a tab")
}
