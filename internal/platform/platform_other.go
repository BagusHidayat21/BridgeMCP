//go:build !linux && !darwin && !windows

package platform

import (
	"context"
	"errors"
)

func hasDesktopSessionOS() bool                           { return false }
func notifyOS(_, _ string)                                {}
func confirmDialogOS(_ context.Context, _, _ string) (bool, bool) { return false, false }
func folderPickerAvailableOS() bool                       { return false }
func pickFolderOS(_ context.Context, _ string) (string, error) {
	return "", errors.New("folder picker unavailable on this OS")
}
func copyClipboardOS(_ string) error { return errors.New("clipboard unavailable on this OS") }
func openBrowserOS(_ string) error   { return errors.New("browser launch unavailable on this OS") }
