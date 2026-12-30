package platform

import "context"

// Notify fires a best-effort native OS notification asynchronously.
func Notify(title, body string) {
	go notifyOS(title, body)
}

// ConfirmDialog shows a native OS approval dialog.
// available is false when no GUI dialog backend exists on the current machine.
func ConfirmDialog(ctx context.Context, title, detail string) (approved bool, available bool) {
	return confirmDialogOS(ctx, title, detail)
}

// FolderPickerAvailable reports whether a native directory chooser is available.
func FolderPickerAvailable() bool {
	return folderPickerAvailableOS()
}

// PickFolder opens a native OS directory chooser and returns "", nil when cancelled.
func PickFolder(ctx context.Context, initialDir string) (string, error) {
	return pickFolderOS(ctx, initialDir)
}

// CopyClipboard copies text to the system clipboard.
func CopyClipboard(text string) error {
	return copyClipboardOS(text)
}

// OpenBrowser opens url in the user's default browser.
func OpenBrowser(url string) error {
	return openBrowserOS(url)
}

// HasDesktopSession reports whether an interactive GUI session is available.
func HasDesktopSession() bool {
	return hasDesktopSessionOS()
}
