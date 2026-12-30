//go:build darwin

package platform

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func hasDesktopSessionOS() bool {
	if os.Getenv("CI") == "true" {
		return false
	}
	return os.Getenv("SSH_CONNECTION") == ""
}

func notifyOS(title, body string) {
	script := fmt.Sprintf(`display notification %q with title %q`, body, title)
	_ = exec.Command("osascript", "-e", script).Run()
}

func confirmDialogOS(ctx context.Context, title, detail string) (bool, bool) {
	if !hasDesktopSessionOS() {
		return false, false
	}
	script := fmt.Sprintf(`button returned of (display dialog %q with title %q buttons {"Deny", "Approve"} default button "Approve")`, detail, title)
	out, err := exec.CommandContext(ctx, "osascript", "-e", script).Output()
	return err == nil && strings.TrimSpace(string(out)) == "Approve", true
}

func folderPickerAvailableOS() bool {
	return true
}

func pickFolderOS(ctx context.Context, _ string) (string, error) {
	out, err := exec.CommandContext(ctx, "osascript", "-e", `POSIX path of (choose folder with prompt "Select Workspace Folder for BridgeMCP")`).Output()
	if err != nil {
		return "", nil
	}
	return strings.TrimSpace(string(out)), nil
}

func copyClipboardOS(text string) error {
	cmd := exec.Command("pbcopy")
	cmd.Stdin = bytes.NewBufferString(text)
	return cmd.Run()
}

func openBrowserOS(url string) error {
	return exec.Command("open", url).Start()
}
