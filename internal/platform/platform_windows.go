//go:build windows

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
	return os.Getenv("CI") != "true"
}

func notifyOS(title, body string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	const ps = `[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime] > $null; ` +
		`$t=[Windows.UI.Notifications.ToastNotificationManager]::GetTemplateContent([Windows.UI.Notifications.ToastTemplateType]::ToastText02); ` +
		`$t.GetElementsByTagName("text")[0].AppendChild($t.CreateTextNode($env:BMCP_TITLE)) > $null; ` +
		`$t.GetElementsByTagName("text")[1].AppendChild($t.CreateTextNode($env:BMCP_BODY)) > $null; ` +
		`[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier("BridgeMCP").Show($t)`
	cmd := exec.CommandContext(ctx, "powershell", "-NoProfile", "-Command", ps)
	cmd.Env = append(os.Environ(), "BMCP_TITLE="+title, "BMCP_BODY="+body)
	cmd.WaitDelay = 2 * time.Second
	_ = cmd.Run()
}

func confirmDialogOS(ctx context.Context, title, detail string) (bool, bool) {
	if !hasDesktopSessionOS() {
		return false, false
	}
	const ps = `Add-Type -AssemblyName PresentationFramework; ` +
		`$r=[System.Windows.MessageBox]::Show($env:BMCP_DETAIL,$env:BMCP_TITLE,'YesNo','Warning'); ` +
		`if($r -eq 'Yes'){exit 0}else{exit 1}`
	cmd := exec.CommandContext(ctx, "powershell", "-NoProfile", "-Command", ps)
	cmd.Env = append(os.Environ(), "BMCP_TITLE="+title, "BMCP_DETAIL="+detail)
	cmd.WaitDelay = 2 * time.Second
	return cmd.Run() == nil, true
}

func folderPickerAvailableOS() bool {
	return true
}

func pickFolderOS(ctx context.Context, initialDir string) (string, error) {
	const ps = `Add-Type -AssemblyName System.Windows.Forms; ` +
		`$d = New-Object System.Windows.Forms.FolderBrowserDialog; ` +
		`$d.Description = 'Select Workspace Folder for BridgeMCP'; ` +
		`if ($env:BMCP_DIR) { $d.SelectedPath = $env:BMCP_DIR }; ` +
		`if ($d.ShowDialog() -eq [System.Windows.Forms.DialogResult]::OK) { Write-Output $d.SelectedPath }`
	cmd := exec.CommandContext(ctx, "powershell", "-NoProfile", "-STA", "-Command", ps)
	cmd.Env = append(os.Environ(), "BMCP_DIR="+initialDir)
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
	cmd := exec.CommandContext(ctx, "clip")
	cmd.Stdin = bytes.NewBufferString(text)
	cmd.WaitDelay = 2 * time.Second
	return cmd.Run()
}

func openBrowserOS(url string) error {
	cmd := exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
