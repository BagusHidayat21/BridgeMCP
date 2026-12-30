//go:build windows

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
	return os.Getenv("CI") != "true"
}

func notifyOS(title, body string) {
	ps := fmt.Sprintf(
		`[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime] > $null; `+
			`$t=[Windows.UI.Notifications.ToastNotificationManager]::GetTemplateContent([Windows.UI.Notifications.ToastTemplateType]::ToastText02); `+
			`$t.GetElementsByTagName("text")[0].AppendChild($t.CreateTextNode(%q)) > $null; `+
			`$t.GetElementsByTagName("text")[1].AppendChild($t.CreateTextNode(%q)) > $null; `+
			`[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier("BridgeMCP").Show($t)`,
		title, body,
	)
	_ = exec.Command("powershell", "-NoProfile", "-Command", ps).Run()
}

func confirmDialogOS(ctx context.Context, title, detail string) (bool, bool) {
	if !hasDesktopSessionOS() {
		return false, false
	}
	ps := fmt.Sprintf(
		`Add-Type -AssemblyName PresentationFramework; `+
			`$r=[System.Windows.MessageBox]::Show(%q,%q,'YesNo','Warning'); `+
			`if($r -eq 'Yes'){exit 0}else{exit 1}`,
		detail, title,
	)
	return exec.CommandContext(ctx, "powershell", "-NoProfile", "-Command", ps).Run() == nil, true
}

func folderPickerAvailableOS() bool {
	return true
}

func pickFolderOS(ctx context.Context, initialDir string) (string, error) {
	ps := "Add-Type -AssemblyName System.Windows.Forms; " +
		"$d = New-Object System.Windows.Forms.FolderBrowserDialog; " +
		"$d.Description = 'Select Workspace Folder for BridgeMCP'; "
	if initialDir != "" {
		ps += fmt.Sprintf("$d.SelectedPath = %q; ", initialDir)
	}
	ps += "if ($d.ShowDialog() -eq [System.Windows.Forms.DialogResult]::OK) { Write-Output $d.SelectedPath }"
	out, err := exec.CommandContext(ctx, "powershell", "-NoProfile", "-STA", "-Command", ps).Output()
	if err != nil {
		return "", nil
	}
	return strings.TrimSpace(string(out)), nil
}

func copyClipboardOS(text string) error {
	cmd := exec.Command("clip")
	cmd.Stdin = bytes.NewBufferString(text)
	return cmd.Run()
}

func openBrowserOS(url string) error {
	return exec.Command("cmd", "/c", "start", "", url).Start()
}
