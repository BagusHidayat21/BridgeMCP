//go:build darwin

package platform

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"strings"
	"time"
)

func hasDesktopSessionOS() bool {
	if os.Getenv("CI") == "true" {
		return false
	}
	return os.Getenv("SSH_CONNECTION") == ""
}

func notifyOS(title, body string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "osascript",
		"-e", "on run argv",
		"-e", "display notification (item 1 of argv) with title (item 2 of argv)",
		"-e", "end run",
		"--", body, title,
	)
	cmd.WaitDelay = 2 * time.Second
	_ = cmd.Run()
}

func confirmDialogOS(ctx context.Context, title, detail string) (bool, bool) {
	if !hasDesktopSessionOS() {
		return false, false
	}
	cmd := exec.CommandContext(ctx, "osascript",
		"-e", "on run argv",
		"-e", `button returned of (display dialog (item 1 of argv) with title (item 2 of argv) buttons {"Deny", "Approve"} default button "Approve")`,
		"-e", "end run",
		"--", detail, title,
	)
	cmd.WaitDelay = 2 * time.Second
	out, err := cmd.Output()
	return err == nil && strings.TrimSpace(string(out)) == "Approve", true
}

func folderPickerAvailableOS() bool {
	return true
}

func pickFolderOS(ctx context.Context, _ string) (string, error) {
	cmd := exec.CommandContext(ctx, "osascript", "-e", `POSIX path of (choose folder with prompt "Select Workspace Folder for BridgeMCP")`)
	cmd.WaitDelay = 2 * time.Second
	out, err := cmd.Output()
	if err != nil {
		return "", nil
	}
	return strings.TrimSpace(string(out)), nil
}

func copyClipboardOS(text string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "pbcopy")
	cmd.Stdin = bytes.NewBufferString(text)
	cmd.WaitDelay = 2 * time.Second
	return cmd.Run()
}

func openBrowserOS(url string) error {
	cmd := exec.Command("open", url)
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
