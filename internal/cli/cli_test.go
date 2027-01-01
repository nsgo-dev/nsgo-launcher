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

// fakeInit stands in for `nsgo init`: it writes the files the launcher edits and records every command.
func fakeInit(calls *[][]string, out string, err error) runner {
	return func(cmd *exec.Cmd) (string, error) {
		*calls = append(*calls, append([]string{cmd.Dir}, cmd.Args...))
		if !slices.Contains(cmd.Args, "init") || cmd.Args[0] != "go" {
			return out, err
		}
		dir := cmd.Args[len(cmd.Args)-1]
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", err
		}
		yaml := "name: app\nid: dev.nsgo.app\n\nbuild:\n  # Kept.\n  targets: [macos_arm64, web]\n"
		if err := os.WriteFile(filepath.Join(dir, "nsgo.yaml"), []byte(yaml), 0o644); err != nil {
			return "", err
		}
		mod := "module example.com/app\n\ngo 1.27\n\nrequire github.com/nsgo-dev/nsgo v0.8.0\n"
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(mod), 0o644); err != nil {
			return "", err
		}
		return out, err
	}
}

func TestCreateAppRunsNSGoInit(t *testing.T) {
	local := t.TempDir()
	for _, tc := range []struct {
		name          string
		req           launcher.CreateProjectRequest
		tool, initArg string
		yaml          string
		replaced      bool
	}{
		{
			name: "release",
			req:  launcher.CreateProjectRequest{Name: "Studio-App", AppID: "dev.acme.studio", InitTemplate: "desktop", Engine: "v0.7.0", Targets: []launcher.TargetPlatform{launcher.TargetLinux, launcher.TargetIOS}},
			tool: "nsgo@v0.7.0", initArg: "-name Studio-App -module example.com/studio-app -template desktop",
			yaml: "name: app\nid: \"dev.acme.studio\"\n\nbuild:\n  # Kept.\n  targets: [linux_x64, ios_simulator]\n",
		},
		{
			name: "no engine, name init refuses",
			req:  launcher.CreateProjectRequest{Name: "笔记"},
			tool: "nsgo@latest", initArg: "-name myapp -module example.com/myapp -template go",
			yaml: "name: \"笔记\"\nid: dev.nsgo.app\n\nbuild:\n  # Kept.\n  targets: [macos_arm64, web]\n",
		},
		{
			name: "local engine",
			req:  launcher.CreateProjectRequest{Name: "app", InitTemplate: "tabs", Engine: "main@abc1234", EnginePath: local},
			tool: "nsgo@latest", initArg: "-name app -module example.com/app -template tabs",
			yaml:     "name: app\nid: dev.nsgo.app\n\nbuild:\n  # Kept.\n  targets: [macos_arm64, web]\n",
			replaced: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls [][]string
			tc.req.Kind, tc.req.ParentDir = launcher.ProjectKindApp, t.TempDir()
			dir, err := projectHooks("", fakeInit(&calls, "", nil)).CreateProject(tc.req)
			if err != nil {
				t.Fatal(err)
			}
			want := tc.req.ParentDir + " go run github.com/nsgo-dev/nsgo/cmd/" + tc.tool + " init " + tc.initArg + " " + dir
			if len(calls) != 1 || strings.Join(calls[0], " ") != want {
				t.Errorf("commands = %q, want %q", calls, want)
			}
			if got, err := os.ReadFile(filepath.Join(dir, "nsgo.yaml")); err != nil || string(got) != tc.yaml {
				t.Errorf("nsgo.yaml = %q (%v), want %q", got, err, tc.yaml)
			}
			mod, err := os.ReadFile(filepath.Join(dir, "go.mod"))
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Contains(string(mod), "replace github.com/nsgo-dev/nsgo => "+filepath.ToSlash(local)); got != tc.replaced {
				t.Errorf("go.mod replaces the engine: %v, want %v:\n%s", got, tc.replaced, mod)
			}
		})
	}
}

// TestCreateAppFailures checks that an app whose template could not be written is not added to the workspace, and that one written in full stays when only its `go mod tidy` failed.
func TestCreateAppFailures(t *testing.T) {
	for _, tc := range []struct {
		name, out string
		kept      bool
	}{
		{name: "no template", out: "go: downloading x\nerror init: no template"},
		{name: "tidy", out: "error init: wrote the app, but go mod tidy failed", kept: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls [][]string
			l := newLauncher(t, "", fakeInit(&calls, tc.out, errors.New("exit status 1")))
			l.OpenNewApp("nsgo-desktop")
			l.SetNewProjectName("some-app")
			l.SetNewProjectPath(t.TempDir())
			l.ToggleNewProjectGit()
			if err := l.CreateProject(); (err == nil) != tc.kept {
				t.Errorf("CreateProject = %v, want success %v", err, tc.kept)
			}
			if got := slices.ContainsFunc(l.Projects(), func(p launcher.Project) bool { return p.Name == "some-app" }); got != tc.kept {
				t.Errorf("the app is in the workspace: %v, want %v", got, tc.kept)
			}
			if !tc.kept && !strings.Contains(l.Toast(), "no template") {
				t.Errorf("toast = %q, want the reason", l.Toast())
			}
		})
	}
}
