// Package toolexec makes the commands the launcher runs. On Windows a console program that a windowed app starts opens a console window of its own, which this keeps from showing.
package toolexec

import (
	"context"
	"os/exec"
)

// Command is exec.Command without a console window.
func Command(name string, args ...string) *exec.Cmd {
	return hideConsole(exec.Command(name, args...))
}

// CommandContext is exec.CommandContext without a console window.
func CommandContext(ctx context.Context, name string, args ...string) *exec.Cmd {
	return hideConsole(exec.CommandContext(ctx, name, args...))
}
