//go:build linux

package platform

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

func hasDesktopSessionOS() bool {
	if os.Getenv("CI") == "true" {
		return false
	}
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return false
	}
	if os.Getenv("DBUS_SESSION_BUS_ADDRESS") != "" {
		return true
	}
	busPath := "/run/user/" + strconv.Itoa(os.Getuid()) + "/bus"
	_, err := os.Stat(busPath)
	return err == nil
}

func notifyOS(title, body string) {
	bin, err := exec.LookPath("notify-send")
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "-a", "BridgeMCP", title, body)
	cmd.WaitDelay = 2 * time.Second
	_ = cmd.Run()
}

func confirmDialogOS(ctx context.Context, title, detail string) (bool, bool) {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return false, false
	}
	if bin, err := exec.LookPath("zenity"); err == nil {
		cmd := exec.CommandContext(ctx, bin,
			"--question",
			"--title="+title,
			"--text="+detail,
			"--ok-label=Approve",
			"--cancel-label=Deny",
			"--width=480",
		)
		cmd.WaitDelay = 2 * time.Second
		return cmd.Run() == nil, true
	}
	if bin, err := exec.LookPath("kdialog"); err == nil {
		cmd := exec.CommandContext(ctx, bin, "--title", title, "--yesno", detail)
		cmd.WaitDelay = 2 * time.Second
		return cmd.Run() == nil, true
	}
	return false, false
}

func folderPickerAvailableOS() bool {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return false
	}
	_, zErr := exec.LookPath("zenity")
	_, kErr := exec.LookPath("kdialog")
	return zErr == nil || kErr == nil
}

func pickFolderOS(ctx context.Context, initialDir string) (string, error) {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return "", errors.New("no GUI display detected; enter folder path manually")
	}
	if bin, err := exec.LookPath("zenity"); err == nil {
		args := []string{
			"--file-selection",
			"--directory",
			"--title=BridgeMCP: Select Workspace Folder",
		}
		if initialDir != "" {
			if !strings.HasSuffix(initialDir, "/") {
				initialDir += "/"
			}
			args = append(args, "--filename="+initialDir)
		}
		cmd := exec.CommandContext(ctx, bin, args...)
		cmd.WaitDelay = 2 * time.Second
		out, err := cmd.Output()
		if err != nil {
			var exitErr *exec.ExitError
			if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
				return "", nil
			}
			return "", err
		}
		return strings.TrimSpace(string(out)), nil
	}
	if bin, err := exec.LookPath("kdialog"); err == nil {
		startDir := initialDir
		if startDir == "" {
			startDir = os.Getenv("HOME")
		}
		cmd := exec.CommandContext(ctx, bin, "--getexistingdirectory", startDir, "--title", "BridgeMCP: Select Workspace Folder")
		cmd.WaitDelay = 2 * time.Second
		out, err := cmd.Output()
		if err != nil {
			var exitErr *exec.ExitError
			if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
				return "", nil
			}
			return "", err
		}
		return strings.TrimSpace(string(out)), nil
	}
	return "", errors.New("folder picker unavailable (install zenity or kdialog)")
}

func copyClipboardOS(text string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var cmd *exec.Cmd
	if bin, err := exec.LookPath("wl-copy"); err == nil {
		cmd = exec.CommandContext(ctx, bin)
	} else if bin, err := exec.LookPath("xclip"); err == nil {
		cmd = exec.CommandContext(ctx, bin, "-selection", "clipboard")
	} else if bin, err := exec.LookPath("xsel"); err == nil {
		cmd = exec.CommandContext(ctx, bin, "--clipboard", "--input")
	} else {
		return fmt.Errorf("no clipboard tool found (install wl-copy or xclip)")
	}
	cmd.Stdin = bytes.NewBufferString(text)
	cmd.WaitDelay = 2 * time.Second
	return cmd.Run()
}

func openBrowserOS(url string) error {
	cmd := exec.Command("xdg-open", url)
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
