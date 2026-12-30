//go:build headless || (darwin && !cgo) || (!linux && !windows && !darwin)

package tray

import "context"

// Supported reports whether native system tray support is compiled into this binary.
const Supported = false

// Run blocks until ctx is cancelled when built without native system tray support.
func Run(ctx context.Context, _ Controller) {
	<-ctx.Done()
}
