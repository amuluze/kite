// Package appbundle provides build-time AppIcon.icns generation for RepoLens.
package appbundle

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

// iconsetSpec maps an iconutil iconset file name to its pixel dimension.
var iconsetSpec = []struct {
	name string
	size int
}{
	{"icon_16x16.png", 16},
	{"icon_16x16@2x.png", 32},
	{"icon_32x32.png", 32},
	{"icon_32x32@2x.png", 64},
	{"icon_128x128.png", 128},
	{"icon_128x128@2x.png", 256},
	{"icon_256x256.png", 256},
	{"icon_256x256@2x.png", 512},
	{"icon_512x512.png", 512},
	{"icon_512x512@2x.png", 1024},
}

// writeIconset renders the 10 standard PNG files of a macOS .iconset directory.
// The artwork is an original branch-and-node motif on a rounded indigo tile,
// rasterized with 2x2 supersampling and pure standard-library Go.
func writeIconset(iconsetDir string) error {
	if err := os.MkdirAll(iconsetDir, 0o755); err != nil {
		return fmt.Errorf("appbundle: create iconset dir: %w", err)
	}
	for _, spec := range iconsetSpec {
		img := renderIcon(spec.size)
		out, err := os.Create(filepath.Join(iconsetDir, spec.name))
		if err != nil {
			return fmt.Errorf("appbundle: create %s: %w", spec.name, err)
		}
		encErr := png.Encode(out, img)
		closeErr := out.Close()
		if encErr != nil {
			return fmt.Errorf("appbundle: encode %s: %w", spec.name, encErr)
		}
		if closeErr != nil {
			return fmt.Errorf("appbundle: close %s: %w", spec.name, closeErr)
		}
	}
	return nil
}

type pt struct{ x, y float64 }

func distToSegment(px, py, ax, ay, bx, by float64) float64 {
	dx, dy := bx-ax, by-ay
	l2 := dx*dx + dy*dy
	t := 0.0
	if l2 > 0 {
		t = ((px-ax)*dx + (py-ay)*dy) / l2
		if t < 0 {
			t = 0
		} else if t > 1 {
			t = 1
		}
	}
	qx, qy := ax+t*dx, ay+t*dy
	return math.Hypot(px-qx, py-qy)
}

func insideRoundedTile(nx, ny, radius float64) bool {
	if nx < 0 || nx > 1 || ny < 0 || ny > 1 {
		return false
	}
	qx := math.Max(math.Max(radius-nx, nx-(1-radius)), 0)
	qy := math.Max(math.Max(radius-ny, ny-(1-radius)), 0)
	return qx*qx+qy*qy <= radius*radius
}

func renderIcon(size int) image.Image {
	const ss = 2
	n := size * ss
	small := image.NewRGBA(image.Rect(0, 0, n, n))
	tileBg := color.RGBA{R: 0x1E, G: 0x40, B: 0xAF, A: 0xFF}
	tileTop := color.RGBA{R: 0x25, G: 0x63, B: 0xEB, A: 0xFF}
	ink := color.RGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}

	// Branch graph geometry in normalized coordinates (y down).
	ax, ay := 0.31, 0.25
	bx, by := 0.31, 0.75
	cx, cy := 0.71, 0.25
	segs := [][4]float64{
		{ax, ay, bx, by},
		{ax, 0.53, 0.50, 0.53},
		{0.50, 0.53, cx, 0.33},
		{cx, 0.33, cx, cy},
	}
	nodes := []pt{{ax, ay}, {bx, by}, {cx, cy}}
	const halfLine = 0.036
	const nodeR = 0.095

	for y := range n {
		ny := (float64(y) + 0.5) / float64(n)
		for x := range n {
			nx := (float64(x) + 0.5) / float64(n)
			if !insideRoundedTile(nx, ny, 0.22) {
				small.SetRGBA(x, y, color.RGBA{})
				continue
			}
			// Subtle vertical gradient between tileTop and tileBg.
			mix := 1 - ny
			c := color.RGBA{
				R: uint8(float64(tileBg.R)*ny + float64(tileTop.R)*mix),
				G: uint8(float64(tileBg.G)*ny + float64(tileTop.G)*mix),
				B: uint8(float64(tileBg.B)*ny + float64(tileTop.B)*mix),
				A: 0xFF,
			}
			white := false
			for _, s := range segs {
				if distToSegment(nx, ny, s[0], s[1], s[2], s[3]) <= halfLine {
					white = true
					break
				}
			}
			if !white {
				for _, nd := range nodes {
					if math.Hypot(nx-nd.x, ny-nd.y) <= nodeR {
						white = true
						break
					}
				}
			}
			if white {
				c = ink
			}
			small.SetRGBA(x, y, c)
		}
	}

	// Box-filter 2x2 downsample into final size image.
	out := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := range size {
		for x := range size {
			var r, g, b, a uint32
			for dy := range ss {
				for dx := range ss {
					i := small.PixOffset(x*ss+dx, y*ss+dy)
					r += uint32(small.Pix[i])
					g += uint32(small.Pix[i+1])
					b += uint32(small.Pix[i+2])
					a += uint32(small.Pix[i+3])
				}
			}
			d := out.PixOffset(x, y)
			out.Pix[d] = uint8(r / (ss * ss))
			out.Pix[d+1] = uint8(g / (ss * ss))
			out.Pix[d+2] = uint8(b / (ss * ss))
			out.Pix[d+3] = uint8(a / (ss * ss))
		}
	}
	return out
}
