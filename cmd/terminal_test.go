package cmd

import (
	"slices"
	"testing"
)

func TestDetectTerminal(t *testing.T) {
	for _, k := range []string{"TERMINAL", "REX_BLOCK", "KITTY_WINDOW_ID", "GHOSTTY_RESOURCES_DIR", "GHOSTTY_BIN_DIR",
		"WEZTERM_PANE", "WEZTERM_UNIX_SOCKET", "ALACRITTY_WINDOW_ID", "ALACRITTY_SOCKET", "FOOT_SERVER_SOCKET", "TERM"} {
		t.Setenv(k, "")
	}
	if got := detectTerminal(); got != "rex" {
		t.Errorf("fallback = %q, want rex", got)
	}

	t.Setenv("TERM", "xterm-kitty")
	if got := detectTerminal(); got != "kitty" {
		t.Errorf("TERM=xterm-kitty: got %q, want kitty", got)
	}

	t.Setenv("REX_BLOCK", "block:x")
	if got := detectTerminal(); got != "rex" {
		t.Errorf("REX_BLOCK set: got %q, want rex", got)
	}

	t.Setenv("TERMINAL", "/opt/bin/foot")
	if got := detectTerminal(); got != "/opt/bin/foot" {
		t.Errorf("TERMINAL set: got %q, want /opt/bin/foot", got)
	}
}

func TestBuildTerminalCmdRex(t *testing.T) {
	cmd := buildTerminalCmd("/opt/homebrew/bin/rex", "SFTP-Mount-nas", "yazi", "/mnt/nas")
	want := []string{"/opt/homebrew/bin/rex", "run", "--label", "SFTP-Mount-nas", "--wait", "--", "yazi", "/mnt/nas"}
	if !slices.Equal(cmd.Args, want) {
		t.Errorf("args = %q, want %q", cmd.Args, want)
	}
}
