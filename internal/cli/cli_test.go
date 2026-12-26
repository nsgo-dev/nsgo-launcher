package cli

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/mod/modfile"

	"github.com/nsgo-dev/nsgo-launcher/pkg/launcher"
)

// open runs the command line args, with a configuration of its own, and returns the launcher it shows.
func open(t *testing.T, args ...string) *launcher.Launcher {
	t.Helper()
	var shown *launcher.Launcher
	var stderr bytes.Buffer
	args = append([]string{"-config", filepath.Join(t.TempDir(), "launcher.yaml")}, args...)
	if code := Run(args, &stderr, func(l *launcher.Launcher) { shown = l }); code != 0 {
		t.Fatalf("Run(%q) = %d: %s", args, code, stderr.String())
	}
	if shown == nil {
		t.Fatalf("Run(%q) showed no launcher", args)
	}
	t.Cleanup(shown.Close)
	return shown
}

func TestRunOpensView(t *testing.T) {
	l := open(t, "-psn_0_12345", "-view", "engine")
	if l.View() != launcher.ViewEngine {
		t.Errorf("view = %q, want engine", l.View())
	}
	if got, want := len(l.GameTemplates()), len(launcher.DefaultTemplates()); got != want {
		t.Errorf("game templates = %d, want %d", got, want)
	}
	if got, want := len(l.AppTemplates()), len(launcher.DefaultAppTemplates()); got != want {
		t.Errorf("app templates = %d, want %d", got, want)
	}
}

func TestRunRefusesWrongCalls(t *testing.T) {
	for _, tc := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"-view", "bogus"}, 2, "unknown -view"},
		{[]string{"extra-arg"}, 2, "no positional arguments"},
		{[]string{"-game", filepath.Join(t.TempDir(), "missing")}, 2, "not an executable file"},
		{[]string{"-bogus"}, 2, "flag provided but not defined"},
		{[]string{"-help"}, 0, "usage: nsgo-launcher"},
	} {
		var stderr bytes.Buffer
		code := Run(tc.args, &stderr, func(*launcher.Launcher) { t.Errorf("Run(%q) showed a launcher", tc.args) })
		if code != tc.code || !strings.Contains(stderr.String(), tc.want) {
			t.Errorf("Run(%q) = %d, %q, want %d with %q", tc.args, code, stderr.String(), tc.code, tc.want)
		}
	}
}

func TestGameDocsDirOnlyInGameCheckout(t *testing.T) {
	t.Chdir(t.TempDir())
	page := filepath.Join("docs", "public", "en", "launcher.md")
	if err := os.MkdirAll(filepath.Dir(page), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(page, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := gameDocsDir(); got != "" {
		t.Errorf("gameDocsDir with other pages = %q, want none", got)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(page), "getting-started.md"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if got, want := gameDocsDir(), filepath.Join("docs", "public"); got != want {
		t.Errorf("gameDocsDir = %q, want %q", got, want)
	}
}

// newLauncher returns a launcher whose project hooks run their commands with run.
func newLauncher(t *testing.T, gameBin string, run runner) *launcher.Launcher {
	t.Helper()
	l := launcher.New(launcher.Options{
		ConfigPath: filepath.Join(t.TempDir(), "launcher.yaml"),
		Hooks:      projectHooks(gameBin, run),
	})
	t.Cleanup(l.Close)
	return l
}

func TestCreateGameRunsGameNew(t *testing.T) {
	gameBin := filepath.Join(t.TempDir(), "game")
	if err := os.WriteFile(gameBin, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	parent := filepath.Join(t.TempDir(), "not", "there", "yet")
	dir := filepath.Join(parent, "hello-game")
	var calls [][]string
	l := newLauncher(t, gameBin, func(cmd *exec.Cmd) (string, error) {
		calls = append(calls, append([]string{cmd.Dir}, cmd.Args...))
		return "", nil
	})
	l.OpenNewProject("rpg2d")
	l.SetNewProjectName("hello-game")
	l.SetNewProjectPath(parent)
	if err := l.CreateProject(); err != nil {
		t.Fatal(err)
	}
	want := [][]string{
		{parent, gameBin, "new", "-name", "hello-game", "-template", "rpg2d", dir},
		{dir, "git", "init"},
	}
	if !slices.EqualFunc(calls, want, slices.Equal) {
		t.Errorf("commands = %q, want %q", calls, want)
	}
}

func TestCreateGameFailureShowsToolOutputInLog(t *testing.T) {
	l := newLauncher(t, "", func(*exec.Cmd) (string, error) {
		return "go: downloading x\nno template\n", errors.New("exit status 1")
	})
	before := len(l.Projects())
	l.OpenNewProject("starter")
	l.SetNewProjectName("broken")
	l.SetNewProjectPath(t.TempDir())
	if err := l.CreateProject(); err == nil {
		t.Fatal("CreateProject succeeded, want the tool's failure")
	}
	if len(l.Projects()) != before {
		t.Error("a project that was not created is in the workspace")
	}
	if toast := l.Toast(); !strings.Contains(toast, "exit status 1") || strings.Contains(toast, "\n") {
		t.Errorf("toast = %q, want the one-line failure", toast)
	}
	if !slices.ContainsFunc(l.Logs(), func(e launcher.LogEntry) bool { return strings.Contains(e.Text, "no template") }) {
		t.Errorf("logs = %+v, want the tool's output", l.Logs())
	}
}

// TestCreateAppKeepsAppWhenTidyFails checks that an app is scaffolded and stays in the workspace when `go mod tidy` fails, as it does offline.
func TestCreateAppKeepsAppWhenTidyFails(t *testing.T) {
	var calls []string
	l := newLauncher(t, "", func(cmd *exec.Cmd) (string, error) {
		calls = append(calls, strings.Join(cmd.Args, " "))
		return "dial tcp: lookup proxy.golang.org: no such host", errors.New("exit status 1")
	})
	parent := t.TempDir()
	l.OpenNewApp("nsgo-desktop")
	l.SetNewProjectName("offline-app")
	l.SetNewProjectPath(parent)
	l.ToggleNewProjectGit()
	if err := l.CreateProject(); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"nsgo.yaml", "go.mod", "main.go"} {
		if _, err := os.Stat(filepath.Join(parent, "offline-app", f)); err != nil {
			t.Error(err)
		}
	}
	if !slices.Equal(calls, []string{"go mod tidy"}) {
		t.Errorf("commands = %q, want go mod tidy alone", calls)
	}
	if !slices.ContainsFunc(l.Projects(), func(p launcher.Project) bool { return p.Name == "offline-app" }) {
		t.Error("the app is not in the workspace")
	}
}

// TestScaffoldAppEngineRequire checks the go.mod engine line for a released, a local and an empty engine selection.
func TestScaffoldAppEngineRequire(t *testing.T) {
	local := t.TempDir()
	for _, tc := range []struct {
		name, engine, path string
		want               []string
		absent             string
	}{
		{name: "semver", engine: "v0.6.1", want: []string{"require github.com/nsgo-dev/nsgo v0.6.1"}, absent: "replace"},
		{name: "empty", want: []string{"require github.com/nsgo-dev/nsgo v0.5.0"}, absent: "replace"},
		{name: "local", engine: "main@abc1234", path: local, want: []string{"require github.com/nsgo-dev/nsgo v0.5.0", "replace github.com/nsgo-dev/nsgo => " + filepath.ToSlash(local)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "app")
			if err := scaffoldApp(dir, launcher.CreateProjectRequest{Kind: launcher.ProjectKindApp, Name: "app", Engine: tc.engine, EnginePath: tc.path}); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
			if err != nil {
				t.Fatal(err)
			}
			if mf, err := modfile.Parse("go.mod", data, nil); err != nil || mf.Module == nil {
				t.Fatalf("go.mod does not parse (%v):\n%s", err, data)
			}
			for _, w := range tc.want {
				if !strings.Contains(string(data), w) {
					t.Errorf("go.mod is missing %q:\n%s", w, data)
				}
			}
			if tc.absent != "" && strings.Contains(string(data), tc.absent) {
				t.Errorf("go.mod has an unexpected %q:\n%s", tc.absent, data)
			}
		})
	}
}
