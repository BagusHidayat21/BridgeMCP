//go:build (linux || windows || (darwin && cgo)) && !headless

package tray

import (
	"context"
	"fmt"

	"fyne.io/systray"

	"bridgemcp/internal/version"
)

// Supported reports whether native system tray support is compiled into this binary.
const Supported = true

// Run starts the native OS system tray loop and blocks until ctx is cancelled or Quit is clicked.
func Run(ctx context.Context, ctl Controller) {
	onReady := func() {
		st := ctl.State()
		systray.SetIcon(platformIcon())
		systray.SetTitle(version.Brand)
		systray.SetTooltip(fmt.Sprintf("%s v%s (%s)", version.Brand, version.Version, st.LocalEndpoint))

		mOpen := systray.AddMenuItem("Open Web Console", "Open the realtime BridgeMCP dashboard in browser")
		mStatus := systray.AddMenuItem("Endpoint: "+st.ActiveEndpoint, "Active MCP endpoint")
		mStatus.Disable()
		systray.AddSeparator()

		mCopyURL := systray.AddMenuItem("Copy Endpoint URL", "Copy active MCP URL to clipboard")
		mCopyTok := systray.AddMenuItem("Copy Bearer Token", "Copy secret Bearer token to clipboard")
		mRotate := systray.AddMenuItem("Rotate Token", "Generate a new 256-bit Bearer token")
		systray.AddSeparator()

		mRO := systray.AddMenuItemCheckbox("Read-Only Mode", "Block all write and exec tools", st.ReadOnly)
		mHITL := systray.AddMenuItemCheckbox("Approval Popups (HITL)", "Require confirmation before mutating actions", st.RequireApproval)
		mAddRoot := systray.AddMenuItem("Add Workspace Folder...", "Allow another local directory")
		systray.AddSeparator()

		mTunnel := systray.AddMenuItem("Start Quick Tunnel", "Start temporary Cloudflare HTTPS tunnel")
		if st.TunnelRunning {
			mTunnel.SetTitle("Stop Quick Tunnel")
		}
		if !st.TunnelAvailable {
			mTunnel.Disable()
		}
		systray.AddSeparator()

		mQuit := systray.AddMenuItem("Quit BridgeMCP", "Stop server and exit")

		syncMenu := func(next State) {
			mStatus.SetTitle("Endpoint: " + next.ActiveEndpoint)
			if next.ReadOnly {
				mRO.Check()
			} else {
				mRO.Uncheck()
			}
			if next.RequireApproval {
				mHITL.Check()
			} else {
				mHITL.Uncheck()
			}
			if next.TunnelRunning {
				mTunnel.SetTitle("Stop Quick Tunnel")
			} else {
				mTunnel.SetTitle("Start Quick Tunnel")
			}
		}
		unsub := ctl.Subscribe(syncMenu)

		go func() {
			defer unsub()
			for {
				select {
				case <-ctx.Done():
					systray.Quit()
					return
				case <-mOpen.ClickedCh:
					ctl.OpenConsole()
				case <-mCopyURL.ClickedCh:
					ctl.CopyEndpoint()
				case <-mCopyTok.ClickedCh:
					ctl.CopyToken()
				case <-mRotate.ClickedCh:
					ctl.RotateToken()
				case <-mRO.ClickedCh:
					ctl.ToggleReadOnly()
				case <-mHITL.ClickedCh:
					ctl.ToggleApproval()
				case <-mAddRoot.ClickedCh:
					go ctl.AddWorkspaceFolder(ctx)
				case <-mTunnel.ClickedCh:
					mTunnel.SetTitle("Working...")
					go ctl.ToggleTunnel(ctx)
				case <-mQuit.ClickedCh:
					ctl.Quit()
					systray.Quit()
					return
				}
			}
		}()
	}

	systray.Run(onReady, func() {})
}
