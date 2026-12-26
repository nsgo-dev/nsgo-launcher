//go:build !js && !wasm

package launcher

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// gameModuleDir returns the source of the nsgo-game version go.mod requires.
func gameModuleDir(t *testing.T) string {
	t.Helper()
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "github.com/nsgo-dev/nsgo-game").Output()
	if err != nil {
		t.Fatalf("go list -m nsgo-game: %v", err)
	}
	return strings.TrimSpace(string(out))
}

// TestTemplatesMatchGameModule checks that the catalog offers exactly the templates `game new` has.
func TestTemplatesMatchGameModule(t *testing.T) {
	entries, err := os.ReadDir(filepath.Join(gameModuleDir(t), "internal", "gamecli", "_templates", "projects"))
	if err != nil {
		t.Fatal(err)
	}
	var want, got []string
	for _, e := range entries {
		want = append(want, e.Name())
	}
	for _, tpl := range DefaultTemplates() {
		got = append(got, tpl.ID)
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("DefaultTemplates = %q, want nsgo-game's %q", got, want)
	}
}

func TestGameCommand(t *testing.T) {
	project := t.TempDir()
	if err := os.WriteFile(filepath.Join(project, "go.mod"), []byte("module x\n\ntool github.com/nsgo-dev/nsgo-game/cmd/game\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	t.Setenv("PATHEXT", ".exe")
	check := func(what, gameBin, dir string, want ...string) {
		t.Helper()
		if got := GameCommand(gameBin, dir, "check").Args; !slices.Equal(got, append(want, "check")) {
			t.Errorf("%s: GameCommand = %q, want %q", what, got, append(want, "check"))
		}
	}
	install := func(name string) string {
		t.Helper()
		path := filepath.Join(bin, name)
		if os.PathSeparator == '\\' {
			path += ".exe"
		}
		if err := os.WriteFile(path, nil, 0o755); err != nil {
			t.Fatal(err)
		}
		return path
	}
	empty := t.TempDir()
	install("nsgo")
	check("nsgo without the extension", "", empty, "go", "run", "github.com/nsgo-dev/nsgo-game/cmd/game@latest")
	extension := install("nsgo-game")
	check("extension on PATH", "", empty, extension)
	game := install("game")
	check("game on PATH", "", empty, game)
	check("project's tool", "", project, "go", "tool", "game")
	check("given executable", extension, project, extension)
}
