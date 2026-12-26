package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"golang.org/x/mod/modfile"

	"github.com/nsgo-dev/nsgo-launcher/internal/gotoolchain"
	"github.com/nsgo-dev/nsgo-launcher/internal/toolexec"
	"github.com/nsgo-dev/nsgo-launcher/pkg/launcher"
)

// runner runs cmd to its end and returns its output, standard error included.
type runner func(cmd *exec.Cmd) (string, error)

func runCommand(cmd *exec.Cmd) (string, error) {
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// projectHooks returns the hooks that create projects on disk: a game with `game new`, which owns the game templates, and an NSGo App from the files scaffoldApp writes.
func projectHooks(gameBin string, run runner) launcher.Hooks {
	return launcher.Hooks{
		DetectGo: detectGo,
		CreateProject: func(req launcher.CreateProjectRequest) (string, error) {
			parent, err := filepath.Abs(expandHome(strings.TrimSpace(req.ParentDir)))
			if err != nil {
				return "", err
			}
			dir := filepath.Join(parent, req.Name)
			if req.Kind == launcher.ProjectKindApp {
				err = scaffoldApp(dir, req)
			} else {
				err = createGame(gameBin, parent, dir, req, run)
			}
			if err != nil {
				return "", err
			}
			if req.InitGit {
				git := toolexec.Command("git", "init")
				git.Dir = dir
				_, _ = run(git)
			}
			return dir, nil
		},
		// A new app's modules are resolved after the launcher has registered it, because `go mod tidy` needs the network and its failure must leave the app in place.
		PrepareProject: func(dir string, req launcher.CreateProjectRequest, logf func(launcher.LogLevel, string)) error {
			if req.Kind != launcher.ProjectKindApp {
				return nil
			}
			logf(launcher.LogInfo, "$ go mod tidy")
			tidy := toolexec.Command("go", "mod", "tidy")
			tidy.Dir = dir
			out, err := run(tidy)
			for line := range strings.SplitSeq(out, "\n") {
				if line = strings.TrimSpace(line); line != "" {
					logf(launcher.LogInfo, line)
				}
			}
			if err != nil {
				return fmt.Errorf("go mod tidy: %w", err)
			}
			return nil
		},
	}
}

// detectGo looks for Go again and puts a newly installed one on the PATH that every command the launcher runs inherits.
func detectGo() launcher.GoToolchain {
	st := gotoolchain.Refresh()
	gotoolchain.EnsureProcessPATH()
	return launcher.GoToolchain{
		Found:       st.Found,
		Version:     st.Version,
		MinVersion:  st.MinVersion,
		TooOld:      st.TooOld,
		DownloadURL: gotoolchain.DownloadURL,
		Error:       st.Err,
	}
}

func createGame(gameBin, parent, dir string, req launcher.CreateProjectRequest, run runner) error {
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return fmt.Errorf("create the project's folder: %w", err)
	}
	template := req.TemplateID
	if !isGameTemplate(template) {
		template = "starter"
	}
	cmd := launcher.GameCommand(gameBin, parent, "new", "-name", req.Name, "-template", template, dir)
	cmd.Dir = parent
	out, err := run(cmd)
	if err != nil {
		if out = strings.TrimSpace(out); out != "" {
			return fmt.Errorf("game new: %w: %s", err, out)
		}
		return fmt.Errorf("game new: %w", err)
	}
	return nil
}

func isGameTemplate(id string) bool {
	for _, t := range launcher.DefaultTemplates() {
		if t.ID == id {
			return true
		}
	}
	return false
}

func expandHome(path string) string {
	if rest, ok := strings.CutPrefix(path, "~/"); ok {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			return filepath.Join(home, rest)
		}
	}
	return path
}

// scaffoldApp writes a one-window NSGo App for req into dir.
func scaffoldApp(dir string, req launcher.CreateProjectRequest) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create app dir: %w", err)
	}
	slug := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(req.Name), " ", "-"))
	if slug == "" {
		slug = "myapp"
	}
	appID := strings.TrimSpace(req.AppID)
	if appID == "" {
		appID = "dev.example." + strings.ReplaceAll(slug, "-", "")
	}
	// A local engine's label (`main@abc1234`) is not a module version: require the newest released one and point it at the checkout with a replace directive.
	eng := strings.TrimSpace(req.Engine)
	if eng == "" || !strings.HasPrefix(eng, "v") {
		eng = "v0.5.0"
	}
	replace := ""
	if p := strings.TrimSpace(req.EnginePath); p != "" {
		abs, err := filepath.Abs(expandHome(p))
		if err != nil {
			return fmt.Errorf("engine path %s: %w", req.EnginePath, err)
		}
		replace = fmt.Sprintf("\nreplace github.com/nsgo-dev/nsgo => %s\n", modfile.AutoQuote(filepath.ToSlash(abs)))
	}
	var targetCodes []string
	for _, t := range req.Targets {
		switch t {
		case launcher.TargetMacOS:
			targetCodes = append(targetCodes, "macos_arm64")
		case launcher.TargetWindows:
			targetCodes = append(targetCodes, "windows_x64")
		case launcher.TargetLinux:
			targetCodes = append(targetCodes, "linux_x64")
		case launcher.TargetWeb:
			targetCodes = append(targetCodes, "web")
		case launcher.TargetAndroid:
			targetCodes = append(targetCodes, "android_arm64")
		case launcher.TargetIOS:
			targetCodes = append(targetCodes, "ios_simulator")
		}
	}
	if len(targetCodes) == 0 {
		targetCodes = []string{"macos_arm64", "windows_x64", "web"}
	}
	nsgoYAML := fmt.Sprintf(`name: %s
id: %s
version: 0.1.0

dev:
  target: native
  hot_reload: true

build:
  output: dist
  open: false
  targets: [%s]
`, req.Name, appID, strings.Join(targetCodes, ", "))

	goMod := fmt.Sprintf(`module example.com/%s

go 1.27

require github.com/nsgo-dev/nsgo %s

tool github.com/nsgo-dev/nsgo/cmd/nsgo
%s`, slug, eng, replace)

	mainGo := fmt.Sprintf(`package main

import (
	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
)

func main() {
	nsgo.Run(func(cx *core.Scope) core.Node {
		return core.View{
			Style: core.Style{
				Width:          core.Pct(100),
				Height:         core.Pct(100),
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
			},
			Children: []core.Node{
				core.Text{Content: %q},
			},
		}
	})
}
`, req.Name)

	if err := os.WriteFile(filepath.Join(dir, "nsgo.yaml"), []byte(nsgoYAML), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(goMod), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "main.go"), []byte(mainGo), 0o644)
}
