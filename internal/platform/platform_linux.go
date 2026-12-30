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
	if bin, err := exec.LookPath("notify-send"); err == nil {
		_ = exec.Command(bin, "-a", "BridgeMCP", title, body).Run()
	}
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
		return cmd.Run() == nil, true
	}
	if bin, err := exec.LookPath("kdialog"); err == nil {
		cmd := exec.CommandContext(ctx, bin, "--title", title, "--yesno", detail)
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
		out, err := exec.CommandContext(ctx, bin, args...).Output()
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
		out, err := exec.CommandContext(ctx, bin, "--getexistingdirectory", startDir, "--title", "BridgeMCP: Select Workspace Folder").Output()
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
	var cmd *exec.Cmd
	if bin, err := exec.LookPath("wl-copy"); err == nil {
		cmd = exec.Command(bin)
	} else if bin, err := exec.LookPath("xclip"); err == nil {
		cmd = exec.Command(bin, "-selection", "clipboard")
	} else if bin, err := exec.LookPath("xsel"); err == nil {
		cmd = exec.Command(bin, "--clipboard", "--input")
	} else {
		return fmt.Errorf("no clipboard tool found (install wl-copy or xclip)")
	}
	cmd.Stdin = bytes.NewBufferString(text)
	return cmd.Run()
}

func openBrowserOS(url string) error {
	return exec.Command("xdg-open", url).Start()
}
