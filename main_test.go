package main

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestBinaryBuildsAndShowsHelp(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "nsgo-launcher")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	out, err := exec.Command(bin, "-help").CombinedOutput()
	if err != nil {
		t.Fatalf("nsgo-launcher -help: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "usage: nsgo-launcher") {
		t.Errorf("nsgo-launcher -help output = %q, want the usage line", out)
	}
}
