package cli

import (
	"cmp"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/semver"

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

// projectHooks returns the hooks that create projects on disk: a game with `game new`, which owns the game templates, and an NSGo App with `nsgo init`, which owns the app templates.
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
				err = createApp(parent, dir, req, run)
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
		// Tidying resolves a local engine's modules and repeats a tidy `nsgo init` failed at. It runs after the launcher has registered the app, because its failure must leave the app in place.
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
	cmd := launcher.GameCommand(gameBin, parent, "new", "-name", req.Name, "-template", req.TemplateID, dir)
	cmd.Dir = parent
	if out, err := run(cmd); err != nil {
		return toolError("game new", err, out)
	}
	return nil
}

func expandHome(path string) string {
	if rest, ok := strings.CutPrefix(path, "~/"); ok {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			return filepath.Join(home, rest)
		}
	}
	return path
}

// initName matches the app names `nsgo init` accepts; the launcher also allows others, such as Chinese ones.
var initName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9 _-]*$`)

// createApp writes the app req describes into dir with `nsgo init` of the selected engine, so the template matches the NSGo it requires, and then applies the request's own settings.
func createApp(parent, dir string, req launcher.CreateProjectRequest, run runner) error {
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return fmt.Errorf("create the project's folder: %w", err)
	}
	// Only a release can be run by version: a local engine's label (`main@abc1234`) is not one, so its app starts from the newest release and is pointed at the checkout below.
	version := "latest"
	if req.EnginePath == "" && semver.IsValid(req.Engine) {
		version = req.Engine
	}
	name := req.Name
	if !initName.MatchString(name) {
		name = "myapp"
	}
	slug := strings.ToLower(strings.ReplaceAll(name, " ", "-"))
	template := cmp.Or(req.InitTemplate, "go")
	init := toolexec.Command("go", "run", "github.com/nsgo-dev/nsgo/cmd/nsgo@"+version, "init", "-name", name, "-module", "example.com/"+slug, "-template", template, dir)
	init.Dir = parent
	// init reports a failed `go mod tidy` after it has written the whole app; PrepareProject runs tidy again and logs why it fails.
	if out, err := run(init); err != nil && !strings.Contains(out, "wrote the app") {
		return toolError("nsgo init", err, out)
	}
	if err := configureApp(filepath.Join(dir, "nsgo.yaml"), name, req); err != nil {
		return err
	}
	if req.EnginePath == "" {
		return nil
	}
	return replaceEngine(filepath.Join(dir, "go.mod"), req.EnginePath)
}

// toolError reports that tool failed with err and what it printed, without the modules Go downloaded first, which would hide the reason in a one-line message.
func toolError(tool string, err error, out string) error {
	var lines []string
	for line := range strings.Lines(out) {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "go: downloading ") {
			lines = append(lines, line)
		}
	}
	if len(lines) == 0 {
		return fmt.Errorf("%s: %w", tool, err)
	}
	return fmt.Errorf("%s: %w: %s", tool, err, strings.Join(lines, "\n"))
}

var (
	yamlName    = regexp.MustCompile(`(?m)^name:.*$`)
	yamlID      = regexp.MustCompile(`(?m)^id:.*$`)
	yamlTargets = regexp.MustCompile(`(?m)^  targets: \[.*\]$`)
)

// configureApp puts req's name, ID and build targets into the nsgo.yaml at path, which `nsgo init` wrote for an app named written. It edits lines to keep the template's comments.
func configureApp(path, written string, req launcher.CreateProjectRequest) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if req.Name != written {
		data = yamlName.ReplaceAllLiteral(data, []byte("name: "+strconv.Quote(req.Name)))
	}
	if id := strings.TrimSpace(req.AppID); id != "" {
		data = yamlID.ReplaceAllLiteral(data, []byte("id: "+strconv.Quote(id)))
	}
	if codes := targetCodes(req.Targets); len(codes) > 0 {
		data = yamlTargets.ReplaceAllLiteral(data, []byte("  targets: ["+strings.Join(codes, ", ")+"]"))
	}
	return os.WriteFile(path, data, 0o644)
}

func targetCodes(targets []launcher.TargetPlatform) []string {
	codes := map[launcher.TargetPlatform]string{
		launcher.TargetMacOS:   "macos_arm64",
		launcher.TargetWindows: "windows_x64",
		launcher.TargetLinux:   "linux_x64",
		launcher.TargetWeb:     "web",
		launcher.TargetAndroid: "android_arm64",
		launcher.TargetIOS:     "ios_simulator",
	}
	var out []string
	for _, t := range targets {
		if code := codes[t]; code != "" {
			out = append(out, code)
		}
	}
	return out
}

// replaceEngine points the go.mod at path at the NSGo checkout in engineDir.
func replaceEngine(path, engineDir string) error {
	abs, err := filepath.Abs(expandHome(strings.TrimSpace(engineDir)))
	if err != nil {
		return fmt.Errorf("engine path %s: %w", engineDir, err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	mod, err := modfile.Parse(path, data, nil)
	if err != nil {
		return err
	}
	if err := mod.AddReplace("github.com/nsgo-dev/nsgo", "", filepath.ToSlash(abs), ""); err != nil {
		return err
	}
	if data, err = mod.Format(); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
