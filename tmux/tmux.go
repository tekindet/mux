package tmux

import (
	"os"
	"os/exec"
	"strings"
)

// Run a tmux command, returns error if it fails
func run(args ...string) error {
	cmd := exec.Command("tmux", args...)
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// Capture output from a tmux command
func output(args ...string) (string, error) {
	cmd := exec.Command("tmux", args...)
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

// SessionExists checks if a tmux session is already running
func SessionExists(name string) bool {
	err := run("has-session", "-t", name)
	return err == nil
}

// NewSession creates a new detached session
func NewSession(name, root string) error {
	return run("new-session", "-d", "-s", name, "-c", root)
}

// NewWindow creates a new window in a session
func NewWindow(session, name, root string) error {
	return run("new-window", "-t", session, "-n", name, "-c", root)
}

// RenameWindow renames the first window
func RenameWindow(session, name string) error {
	return run("rename-window", "-t", session+":0", name)
}

// SplitWindow splits the current window into a pane
func SplitWindow(session, root, layout string) error {
	args := []string{"split-window", "-t", session, "-c", root}
	if layout == "main-vertical" {
		args = append(args, "-h") // horizontal split
	}
	return run(args...)
}

// SendKeys sends a command to a session window
func SendKeys(target, cmd string) error {
	return run("send-keys", "-t", target, cmd, "Enter")
}

// SelectLayout applies a tmux layout to a window
func SelectLayout(target, layout string) error {
	return run("select-layout", "-t", target, layout)
}

// KillSession kills a tmux session
func KillSession(name string) error {
	return run("kill-session", "-t", name)
}

// Attach attaches to a session, replacing current process
func Attach(name string) error {
	cmd := exec.Command("tmux", "attach", "-t", name)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// ListSessions returns all active tmux sessions
func ListSessions() ([]string, error) {
	out, err := output("list-sessions", "-F", "#{session_name}")
	if err != nil {
		return nil, err
	}
	if out == "" {
		return []string{}, nil
	}
	return strings.Split(out, "\n"), nil
}
