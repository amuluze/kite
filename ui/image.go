package ui

import (
	"errors"
	"image"
	"image/draw"
	_ "image/gif" // register GIF decoding for LoadImage
	_ "image/jpeg"
	_ "image/png"
	"io"
)

// Image is an immutable platform-independent bitmap handle wrapping decoded
// pixels and dimensions. Pixels are stored internally as 8-bit premultiplied
// RGBA (four bytes per pixel, R first) so native backends can upload them
// without per-frame conversion. Create with NewImage or LoadImage.
type Image struct {
	w, h int
	pix  []byte
}

// NewImage creates an Image from straight-alpha (non-premultiplied) RGBA bytes
// with 4 bytes per pixel in row-major top-left order (length must equal
// width*height*4). It returns an error for non-positive dimensions, mismatched
// byte length or overflowing size instead of panicking. The input slice is
// copied and may be reused by the caller afterwards.
func NewImage(width, height int, rgba []byte) (*Image, error) {
	if width <= 0 || height <= 0 {
		return nil, errors.New("ui: image dimensions must be positive")
	}
	want := int64(width) * int64(height) * 4
	if want > int64(len(rgba)) || int64(len(rgba)) != want {
		return nil, errors.New("ui: image RGBA byte length must equal width*height*4")
	}
	pix := make([]byte, int(want))
	for i := 0; i < len(pix); i += 4 {
		a := rgba[i+3]
		pix[i] = uint8((uint32(rgba[i])*uint32(a) + 127) / 255)
		pix[i+1] = uint8((uint32(rgba[i+1])*uint32(a) + 127) / 255)
		pix[i+2] = uint8((uint32(rgba[i+2])*uint32(a) + 127) / 255)
		pix[i+3] = a
	}
	return &Image{w: width, h: height, pix: pix}, nil
}

// LoadImage decodes a PNG, JPEG or GIF image from r using only the Go standard
// library into an Image. Decode errors (including nil r or corrupt data) are
// returned as errors and never panic. Decoding runs on the calling goroutine;
// for large files call LoadImage inside Async on a worker goroutine and deliver
// the resulting *Image on the main thread before assigning it to a node.
func LoadImage(r io.Reader) (*Image, error) {
	if r == nil {
		return nil, errors.New("ui: LoadImage called with nil reader")
	}
	src, _, err := image.Decode(r)
	if err != nil {
		return nil, err
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return nil, errors.New("ui: decoded image has empty bounds")
	}
	nrgba := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.Draw(nrgba, nrgba.Bounds(), src, b.Min, draw.Src)
	return NewImage(w, h, nrgba.Pix)
}

// Width returns the image width in pixels.
func (im *Image) Width() int {
	if im == nil {
		return 0
	}
	return im.w
}

// Height returns the image height in pixels.
func (im *Image) Height() int {
	if im == nil {
		return 0
	}
	return im.h
}

// PremultipliedRGBA returns the internal read-only 8-bit premultiplied RGBA
// pixel buffer (w*4 bytes per row). Callers such as rendering backends must not
// modify the returned slice; its length is always Width()*Height()*4.
func (im *Image) PremultipliedRGBA() []byte {
	if im == nil {
		return nil
	}
	return im.pix
}

// DrawRect returns the destination rectangle into which the image of natural
// pixel dimensions should be drawn inside dst under fit (caller clips dst for
// FitCover/FitOriginal overflow).
func (im *Image) DrawRect(dst Rect, fit ImageFit) Rect {
	if im == nil {
		return dst
	}
	return imageDrawRect(im.w, im.h, dst, fit)
}

// ImageFit controls how an image scales into its destination rectangle.
type ImageFit uint8

const (
	// FitContain scales the image uniformly to fit entirely inside the
	// destination rectangle (default), centered.
	FitContain ImageFit = iota
	// FitCover scales the image uniformly to cover the destination rectangle,
	// centered; overflow is clipped to the destination rectangle.
	FitCover
	// FitStretch scales the image independently on each axis to exactly fill
	// the destination rectangle.
	FitStretch
	// FitOriginal draws at the image's pixel dimensions (1 pixel = 1 point),
	// centered and clipped to the destination rectangle.
	FitOriginal
)

// ImageSmoothing controls sampling interpolation quality when scaling an image.
type ImageSmoothing uint8

const (
	// SmoothAuto lets the backend choose interpolation quality (default).
	SmoothAuto ImageSmoothing = iota
	// SmoothLinear requests bilinear smoothing.
	SmoothLinear
	// SmoothNearest requests nearest-neighbor sampling.
	SmoothNearest
)

// ImageOp is the type-specific payload for OpImage. The destination rectangle
// and corner clip radius live in Op.Rect and Op.Radius; Ref indexes Scene.Images.
type ImageOp struct {
	Img       *Image
	Fit       ImageFit
	Smoothing ImageSmoothing
}

// imageDrawRect returns the draw rectangle for drawing an image of natural
// size (iw, ih) into dst under fit (aspect-preserving placement; FitCover and
// FitOriginal rely on clipping dst to hide overflow).
func imageDrawRect(iw, ih int, dst Rect, fit ImageFit) Rect {
	if iw <= 0 || ih <= 0 || dst.W <= 0 || dst.H <= 0 {
		return dst
	}
	fw, fh := float64(iw), float64(ih)
	switch fit {
	case FitStretch:
		return dst
	case FitOriginal:
		return Rect{X: dst.X + (dst.W-fw)/2, Y: dst.Y + (dst.H-fh)/2, W: fw, H: fh}
	case FitCover:
		s := dst.W / fw
		if dst.H/fh > s {
			s = dst.H / fh
		}
		w, h := fw*s, fh*s
		return Rect{X: dst.X + (dst.W-w)/2, Y: dst.Y + (dst.H-h)/2, W: w, H: h}
	default: // FitContain
		s := dst.W / fw
		if dst.H/fh < s {
			s = dst.H / fh
		}
		w, h := fw*s, fh*s
		return Rect{X: dst.X + (dst.W-w)/2, Y: dst.Y + (dst.H-h)/2, W: w, H: h}
	}
}
