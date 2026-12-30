package tray

import (
	"bytes"
	"context"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
)

// State describes the live status rendered in the system tray menu.
type State struct {
	ConsoleURL      string
	LocalEndpoint   string
	ActiveEndpoint  string
	TunnelRunning   bool
	TunnelAvailable bool
	ReadOnly        bool
	RequireApproval bool
}

// Controller connects tray menu actions to the running BridgeMCP app.
type Controller interface {
	State() State
	Subscribe(fn func(State)) func()
	OpenConsole()
	CopyEndpoint()
	CopyToken()
	RotateToken()
	ToggleReadOnly()
	ToggleApproval()
	AddWorkspaceFolder(ctx context.Context)
	ToggleTunnel(ctx context.Context)
	Quit()
}

// IconPNG builds a crisp 32x32 orange (#EA580C) BridgeMCP icon as PNG bytes.
func IconPNG() []byte {
	const size = 32
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	bg := color.NRGBA{R: 234, G: 88, B: 12, A: 255}
	fg := color.NRGBA{R: 255, G: 255, B: 255, A: 255}

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			// Subtle rounded corners (radius 6)
			if (x < 5 && y < 5 && (5-x)*(5-x)+(5-y)*(5-y) > 25) ||
				(x >= size-5 && y < 5 && (x-(size-6))*(x-(size-6))+(5-y)*(5-y) > 25) ||
				(x < 5 && y >= size-5 && (5-x)*(5-x)+(y-(size-6))*(y-(size-6)) > 25) ||
				(x >= size-5 && y >= size-5 && (x-(size-6))*(x-(size-6))+(y-(size-6))*(y-(size-6)) > 25) {
				continue
			}
			img.Set(x, y, bg)
		}
	}

	// Minimal architectural bridge glyph
	for x := 6; x < 26; x++ {
		img.Set(x, 22, fg)
		img.Set(x, 23, fg)
	}
	for y := 10; y < 23; y++ {
		img.Set(8, y, fg)
		img.Set(9, y, fg)
		img.Set(22, y, fg)
		img.Set(23, y, fg)
	}
	for x := 9; x < 23; x++ {
		img.Set(x, 10, fg)
		img.Set(x, 11, fg)
	}

	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

// IconICO wraps IconPNG() inside a valid Windows ICO container (PNG-in-ICO).
func IconICO() []byte {
	pngBytes := IconPNG()
	var buf bytes.Buffer
	// ICONDIR (6 bytes)
	_ = binary.Write(&buf, binary.LittleEndian, uint16(0)) // reserved
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1)) // type: icon
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1)) // image count
	// ICONDIRENTRY (16 bytes)
	buf.WriteByte(32)                                            // width
	buf.WriteByte(32)                                            // height
	buf.WriteByte(0)                                             // color palette
	buf.WriteByte(0)                                             // reserved
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))       // color planes
	_ = binary.Write(&buf, binary.LittleEndian, uint16(32))      // bits per pixel
	_ = binary.Write(&buf, binary.LittleEndian, uint32(len(pngBytes)))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(6+16)) // offset
	buf.Write(pngBytes)
	return buf.Bytes()
}
