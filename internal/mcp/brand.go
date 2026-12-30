package mcp

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
	"net/http"
	"sync"

	"bridgemcp/internal/security"
)

const brandIconSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100">
  <rect width="100" height="100" rx="22" fill="#EA580C" />
  <rect x="22" y="45.5" width="56" height="9" rx="4.5" fill="#FFFFFF" />
  <circle cx="22" cy="22" r="9.25" fill="#FFFFFF" />
  <circle cx="50" cy="22" r="9.25" fill="#FFFFFF" fill-opacity="0.34" />
  <circle cx="78" cy="22" r="9.25" fill="#FFFFFF" />
  <circle cx="22" cy="50" r="9.25" fill="#FFFFFF" />
  <circle cx="50" cy="50" r="9.25" fill="#FFFFFF" />
  <circle cx="78" cy="50" r="9.25" fill="#FFFFFF" />
  <circle cx="22" cy="78" r="9.25" fill="#FFFFFF" />
  <circle cx="50" cy="78" r="9.25" fill="#FFFFFF" fill-opacity="0.34" />
  <circle cx="78" cy="78" r="9.25" fill="#FFFFFF" />
</svg>
`

var (
	brandPNG128Once sync.Once
	brandPNG128Data []byte

	brandICOOnce sync.Once
	brandICOData []byte
)

func brandIconPNG128() []byte {
	brandPNG128Once.Do(func() {
		brandPNG128Data = renderBrandPNG(128)
	})
	return brandPNG128Data
}

func brandIconICO() []byte {
	brandICOOnce.Do(func() {
		png32 := renderBrandPNG(32)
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
		_ = binary.Write(&buf, binary.LittleEndian, uint32(len(png32)))
		_ = binary.Write(&buf, binary.LittleEndian, uint32(6+16))
		buf.Write(png32)
		brandICOData = buf.Bytes()
	})
	return brandICOData
}

// renderBrandPNG renders the BridgeMCP orange rounded square + 3x3 node grid
// matching web/public/favicon.svg with 4x4 supersampled anti-aliasing.
func renderBrandPNG(size int) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	const ss = 4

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
		cx := math.Max(rx+rad, math.Min(x, rx+w-rad))
		cy := math.Max(ry+rad, math.Min(y, ry+h-rad))
		dx := x - cx
		dy := y - cy
		return dx*dx+dy*dy <= rad*rad
	}

	const bgR, bgG, bgB = 234.0, 88.0, 12.0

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
					// Horizontal bridge bar
					if inRoundedRect(u, v, 22, 45.5, 56, 9, 4.5) {
						cr, cg, cb = 255, 255, 255
					}
					// 3x3 node grid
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
			samples := float64(ss * ss)
			img.SetNRGBA(px, py, color.NRGBA{
				R: uint8(math.Round(rSum / aSum)),
				G: uint8(math.Round(gSum / aSum)),
				B: uint8(math.Round(bSum / aSum)),
				A: uint8(math.Round((aSum / samples) * 255.0)),
			})
		}
	}

	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func (h *Handler) handleBrandIcon(contentType string, payload func() []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		snap := h.cfg.Snapshot()
		security.ApplySecurityHeaders(w, r.Header.Get("Origin"), snap)
		if !snap.IsAllowedHost(r.Host, h.port()) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "Forbidden: invalid Host header"})
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method Not Allowed"})
			return
		}
		data := payload()
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Cache-Control", "public, max-age=86400")
		w.WriteHeader(http.StatusOK)
		if r.Method == http.MethodGet {
			_, _ = w.Write(data)
		}
	}
}
