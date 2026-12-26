package toolexec

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestToolsStartWithoutConsole keeps the launcher's code from starting commands around this package, which would flash console windows on Windows.
func TestToolsStartWithoutConsole(t *testing.T) {
	direct := regexp.MustCompile(`\bexec\.Command(Context)?\(`)
	root := filepath.Join("..", "..")
	for _, dir := range []string{"internal", "pkg"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || filepath.Base(path) == "toolexec.go" {
				return nil
			}
			src, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if direct.Match(src) {
				t.Errorf("%s starts a command with os/exec instead of toolexec", path)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
