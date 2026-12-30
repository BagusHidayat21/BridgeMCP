package tray

import (
	"bytes"
	"context"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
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

// IconPNG builds a crisp 32x32 orange (#EA580C) 3x3 node-grid BridgeMCP icon matching web/public/favicon.svg.
func IconPNG() []byte {
	const (
		size = 32
		ss   = 4
		bgR  = 234.0
		bgG  = 88.0
		bgB  = 12.0
	)
	img := image.NewNRGBA(image.Rect(0, 0, size, size))

	type dot struct {
		cx, cy, r float64
		alpha     float64
	}
	dots := []dot{
		{22, 22, 9.25, 1.0},
		{50, 22, 9.25, 0.34},
		{78, 22, 9.25, 1.0},
		{22, 50, 9.25, 1.0},
		{50, 50, 9.25, 1.0},
		{78, 50, 9.25, 1.0},
		{22, 78, 9.25, 1.0},
		{50, 78, 9.25, 0.34},
		{78, 78, 9.25, 1.0},
	}

	inRoundedRect := func(x, y, rx, ry, w, h, rad float64) bool {
		if x < rx || x > rx+w || y < ry || y > ry+h {
			return false
		}
		cx := max(rx+rad, min(x, rx+w-rad))
		cy := max(ry+rad, min(y, ry+h-rad))
		dx := x - cx
		dy := y - cy
		return dx*dx+dy*dy <= rad*rad
	}

	for py := 0; py < size; py++ {
		for px := 0; px < size; px++ {
			var rSum, gSum, bSum, aSum float64
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					u := (float64(px) + (float64(sx)+0.5)/float64(ss)) / float64(size) * 100.0
					v := (float64(py) + (float64(sy)+0.5)/float64(ss)) / float64(size) * 100.0
					if !inRoundedRect(u, v, 0, 0, 100, 100, 22) {
						continue
					}
					cr, cg, cb := bgR, bgG, bgB
					if inRoundedRect(u, v, 22, 45.5, 56, 9, 4.5) {
						cr, cg, cb = 255, 255, 255
					}
					for _, d := range dots {
						dx := u - d.cx
						dy := v - d.cy
						if dx*dx+dy*dy <= d.r*d.r {
							cr = cr*(1-d.alpha) + 255*d.alpha
							cg = cg*(1-d.alpha) + 255*d.alpha
							cb = cb*(1-d.alpha) + 255*d.alpha
						}
					}
					rSum += cr
					gSum += cg
					bSum += cb
					aSum += 1.0
				}
			}
			if aSum == 0 {
				continue
			}
			img.SetNRGBA(px, py, color.NRGBA{
				R: uint8(math.Round(rSum / aSum)),
				G: uint8(math.Round(gSum / aSum)),
				B: uint8(math.Round(bSum / aSum)),
				A: uint8(math.Round((aSum / float64(ss*ss)) * 255.0)),
			})
		}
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
	buf.WriteByte(32)                                       // width
	buf.WriteByte(32)                                       // height
	buf.WriteByte(0)                                        // color palette
	buf.WriteByte(0)                                        // reserved
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))  // color planes
	_ = binary.Write(&buf, binary.LittleEndian, uint16(32)) // bits per pixel
	_ = binary.Write(&buf, binary.LittleEndian, uint32(len(pngBytes)))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(6+16)) // offset
	buf.Write(pngBytes)
	return buf.Bytes()
}
