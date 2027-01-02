package ui

import (
	"fmt"
	"math"
	"unicode/utf8"
)

// paintCallbackDepth is non-zero while a user's Node.Draw or Node.DrawOver
// callback is executing on this thread (Kite paints on the main thread).
// Signal.Set refuses to run during that window so display-list building cannot
// mutate reactive state mid-paint.
var paintCallbackDepth int

// Canvas writes platform-independent drawing commands into the current
// Scene buffer of a node during its Draw or DrawOver callback. Canvas methods
// never expose a native CGContext; emitted commands are pure Go values replayed
// by the backend on every painted frame.
type Canvas struct {
	s      *Scene
	node   *Node
	bounds Rect
	th     *Theme
	stack  []OpKind
	eng    *Engine // measures the mono batch; nil on a Canvas no engine built
}

// Bounds returns the node's content rectangle in local layout coordinates
// (the same Rect passed to the Draw or DrawOver callback).
func (c *Canvas) Bounds() Rect { return c.bounds }

// Theme returns the resolved *Theme for the drawing node (including dark/light
// theme colors and Metrics) so Canvas callbacks can use theme colors as concrete
// ui.Color values without hardcoding DefaultTheme. Falls back to &DefaultTheme
// when no node theme is bound. ThemeColor constants like ThemeSurface are token
// identifiers for style attributes, not Color values; use c.Theme().Surface here.
func (c *Canvas) Theme() *Theme {
	if c.th != nil {
		return c.th
	}
	return &DefaultTheme
}

// FillRect fills rectangle r with color, with an optional corner radius.
func (c *Canvas) FillRect(r Rect, color Color, radius ...float64) {
	rad := 0.0
	if len(radius) > 0 {
		rad = radius[0]
	}
	c.s.Ops = append(c.s.Ops, Op{Kind: OpRect, Rect: r, Radius: rad, Color: color})
}

// StrokeRect strokes rectangle r with color and line width, with an optional
// corner radius.
func (c *Canvas) StrokeRect(r Rect, color Color, width float64, radius ...float64) {
	if width <= 0 || color.A <= 0 {
		return
	}
	rad := 0.0
	if len(radius) > 0 {
		rad = radius[0]
	}
	c.s.Ops = append(c.s.Ops, Op{Kind: OpStrokeRect, Rect: r.Inset(width / 2), Radius: max(0, rad-width/2), Color: color, Width: width})
}

// DrawPath emits p with full fill and stroke styling (fill rule, line cap/join,
// dash pattern). Dash slices are copied so later caller mutations do not
// retroactively alter emitted scenes.
func (c *Canvas) DrawPath(p Path, style PathStyle) {
	if p.Empty() {
		return
	}
	if len(style.Dash) > 0 {
		style.Dash = append([]float64(nil), style.Dash...)
	} else {
		style.Dash = nil
	}
	idx := len(c.s.Paths)
	c.s.Paths = append(c.s.Paths, p)
	c.s.PathStyles = append(c.s.PathStyles, style)
	c.s.Ops = append(c.s.Ops, Op{
		Kind:  OpPath,
		Rect:  p.Bounds(),
		Color: style.FillColor,
		Width: style.StrokeWidth,
		Ref:   idx,
	})
}

// FillPath fills p with color under rule (default FillNonZero).
func (c *Canvas) FillPath(p Path, color Color, rule ...FillRule) {
	fr := FillNonZero
	if len(rule) > 0 {
		fr = rule[0]
	}
	c.DrawPath(p, PathStyle{FillColor: color, FillRule: fr})
}

// StrokePath strokes p with line width and color (round line cap/join via
// DrawPath if custom cap or join styling is needed).
func (c *Canvas) StrokePath(p Path, width float64, color Color) {
	c.DrawPath(p, PathStyle{StrokeColor: color, StrokeWidth: width})
}

// DrawImage draws img into dst using fit (FitContain default when caller passes
// 0) and an optional corner clip radius. A nil image is a no-op.
func (c *Canvas) DrawImage(img *Image, dst Rect, fit ImageFit, radius ...float64) {
	c.DrawImageSmoothing(img, dst, fit, SmoothAuto, radius...)
}

// DrawImageSmoothing draws img into dst with fit and sampling interpolation
// smoothing and an optional corner clip radius.
func (c *Canvas) DrawImageSmoothing(img *Image, dst Rect, fit ImageFit, smoothing ImageSmoothing, radius ...float64) {
	if img == nil {
		return
	}
	rad := 0.0
	if len(radius) > 0 {
		rad = radius[0]
	}
	idx := len(c.s.Images)
	c.s.Images = append(c.s.Images, ImageOp{Img: img, Fit: fit, Smoothing: smoothing})
	c.s.Ops = append(c.s.Ops, Op{Kind: OpImage, Rect: dst, Radius: rad, Ref: idx})
}

// FillGradient fills rectangle r (with optional corner radius) with linear
// gradient g whose start and end points are normalized 0..1 fractions of r.
func (c *Canvas) FillGradient(r Rect, g LinearGradient, radius ...float64) {
	rad := 0.0
	if len(radius) > 0 {
		rad = radius[0]
	}
	if len(g.Stops) > 0 {
		g.Stops = append([]GradientStop(nil), g.Stops...)
	}
	idx := len(c.s.Gradients)
	c.s.Gradients = append(c.s.Gradients, g)
	c.s.Ops = append(c.s.Ops, Op{Kind: OpLinearGradient, Rect: r, Radius: rad, Ref: idx})
}

// DrawShadow draws an outer drop shadow for a shape of bounds r, corner radius
// and shadow parameters sh. Draw shadows before the shape's own fill.
func (c *Canvas) DrawShadow(r Rect, sh Shadow, radius ...float64) {
	rad := 0.0
	if len(radius) > 0 {
		rad = radius[0]
	}
	idx := len(c.s.Shadows)
	c.s.Shadows = append(c.s.Shadows, sh)
	c.s.Ops = append(c.s.Ops, Op{Kind: OpShadow, Rect: r, Radius: rad, Ref: idx})
}

// PushOpacity pushes a group opacity layer over subsequent Canvas commands.
// alpha is clamped to [0, 1]. Pair with PopOpacity (LIFO).
func (c *Canvas) PushOpacity(alpha float64) {
	c.s.Ops = append(c.s.Ops, Op{Kind: OpPushLayer, Value: clampAlpha(alpha)})
	c.stack = append(c.stack, OpPushLayer)
}

// PopOpacity closes the innermost unmatched PushOpacity if it is on top of
// Canvas's local stack; otherwise it is a no-op. Any pushes left open when the
// callback returns are automatically popped by Kite.
func (c *Canvas) PopOpacity() {
	if len(c.stack) == 0 || c.stack[len(c.stack)-1] != OpPushLayer {
		return
	}
	c.stack = c.stack[:len(c.stack)-1]
	c.s.Ops = append(c.s.Ops, Op{Kind: OpPopLayer})
}

// PushTransform pushes an affine transform applied to subsequent Canvas
// commands. Singular or non-finite matrices are ignored. Pair with
// PopTransform (LIFO).
func (c *Canvas) PushTransform(t AffineTransform) {
	if !t.invertible() || t.IsIdentity() {
		return
	}
	idx := len(c.s.Transforms)
	c.s.Transforms = append(c.s.Transforms, t)
	c.s.Ops = append(c.s.Ops, Op{Kind: OpPushTransform, Ref: idx})
	c.stack = append(c.stack, OpPushTransform)
}

// PopTransform closes the innermost unmatched PushTransform if it is on top
// of Canvas's local stack; otherwise it is a no-op. Open pushes are closed
// automatically when the callback returns.
func (c *Canvas) PopTransform() {
	if len(c.stack) == 0 || c.stack[len(c.stack)-1] != OpPushTransform {
		return
	}
	c.stack = c.stack[:len(c.stack)-1]
	c.s.Ops = append(c.s.Ops, Op{Kind: OpPopTransform})
}

type cachedPathEntry struct {
	rect Rect
	path Path
}

// CachedPath returns the Path built by build for key, rebuilding it only when
// key was not cached before or the callback's bounds Rect (origin or size)
// changed. Unchanged repaints reuse the cached Path value without calling build.
// Cache entries are held per owning node (not globally) and keyed by key: a
// rebuild with the same key replaces that key's previous entry. Callers must use
// a bounded set of semantic keys per node and must not rely on an internal entry
// eviction policy or retention limit for unused keys. If build is nil, CachedPath
// returns Path{}. On a Canvas not attached to a node, it calls build directly
// without caching.
func (c *Canvas) CachedPath(key string, build func() Path) Path {
	if build == nil {
		return Path{}
	}
	if c.node != nil {
		inter := c.node.ensureInter()
		if inter.pathCache == nil {
			inter.pathCache = make(map[string]cachedPathEntry)
		}
		if e, ok := inter.pathCache[key]; ok && e.rect == c.bounds {
			return e.path
		}
		p := build()
		inter.pathCache[key] = cachedPathEntry{rect: c.bounds, path: p}
		return p
	}
	return build()
}

func (e *Engine) runCanvasCallback(n *Node, s *Scene, fn func(*Canvas, Rect)) {
	if fn == nil {
		return
	}
	cr := n.contentRect()
	c := &Canvas{s: s, node: n, bounds: cr, th: n.resolvedTheme(), stack: make([]OpKind, 0, 4), eng: e}
	paintCallbackDepth++
	defer func() {
		paintCallbackDepth--
		// Unwind any pushes left open by the user callback in LIFO order, even
		// if the user callback panicked, so Scene stacks stay strictly balanced.
		for len(c.stack) > 0 {
			top := c.stack[len(c.stack)-1]
			c.stack = c.stack[:len(c.stack)-1]
			if top == OpPushLayer {
				s.Ops = append(s.Ops, Op{Kind: OpPopLayer})
			} else {
				s.Ops = append(s.Ops, Op{Kind: OpPopTransform})
			}
		}
	}()
	fn(c, cr)
}

// Draw registers fn to run during scene painting after the node's own
// background, border and built-in content, and before its children. fn receives
// a Canvas and the node's content Rect in local layout coordinates; it is
// re-executed whenever the display list is rebuilt.
//
// Inside fn read reactive values with Peek() rather than Get(), and never call
// Signal.Set (doing so panics); to refresh from an external source use an Effect
// that calls Repaint(). Geometry built for given bounds can be cached with
// Canvas.CachedPath. Passing nil removes a previously registered Draw handler.
func (n *Node) Draw(fn func(*Canvas, Rect)) *Node {
	if n == nil {
		return n
	}
	n.ensureInter().drawFn = fn
	n.paintChanged()
	return n
}

// DrawOver registers fn to run during scene painting after all children of n
// (and after Scroll viewport clipping, overlaying the subtree). It receives a
// Canvas and n's content Rect in local layout coordinates. Signal.Set is
// forbidden inside fn; use Peek() and Effect-driven Repaint() instead. Passing
// nil removes the handler.
func (n *Node) DrawOver(fn func(*Canvas, Rect)) *Node {
	if n == nil {
		return n
	}
	n.ensureInter().drawOverFn = fn
	n.paintChanged()
	return n
}

// Repaint marks n's engine display list dirty and requests a redraw so Draw and
// DrawOver callbacks run again without relayout. Useful after mutating plain
// Go state read with Peek inside a Draw callback.
func (n *Node) Repaint() *Node {
	if n != nil && n.engine != nil {
		n.engine.Repaint()
	}
	return n
}

// Repaint marks the display list dirty and requests a native redraw without
// re-running layout. Callbacks registered with Draw and DrawOver run again on
// the next Scene build or drawRect pass.
func (e *Engine) Repaint() {
	if e != nil {
		e.invalidateNow()
	}
}

// Transform applies a 2D affine transform to the painting and pointer hit
// testing of n and its subtree (in local layout coordinates, around the
// origin of that space — use RotateAround/ScaleAround to pivot around a point).
// Hit testing, text caret index lookup, FocusedCaretRect and AccessibilitySnapshot
// Bounds all apply the matching inverse or forward matrix so transformed
// controls remain accurately interactive. Non-invertible or non-finite matrices
// (including the zero AffineTransform) are ignored (treated as identity).
// IdentityTransform() clears a previous transform.
func (n *Node) Transform(t AffineTransform) *Node {
	if n == nil {
		return n
	}
	inter := n.ensureInter()
	if !t.invertible() || t.IsIdentity() {
		inter.transformSet = false
		inter.transform = IdentityTransform()
	} else {
		inter.transformSet = true
		inter.transform = t
	}
	n.paintChanged()
	return n
}

// Opacity sets group opacity alpha in [0, 1] for n's entire painted subtree via
// a transparency layer (so overlapping children inside n blend as one group
// rather than compounding alpha). Values are clamped to [0, 1]; 1 (or unset)
// emits no layer. Opacity affects painting only and does not disable input.
func (n *Node) Opacity(v float64) *Node {
	if n == nil {
		return n
	}
	inter := n.ensureInter()
	inter.opacity = clampAlpha(v)
	inter.opacitySet = true
	n.paintChanged()
	return n
}

// LineHeight sets a minimum line box height in points for multi-line Wrap and
// TextArea layout and painting (raising the theme or font-derived line height
// when larger). Non-positive values clear the override.
func (n *Node) LineHeight(h float64) *Node {
	if n == nil {
		return n
	}
	if math.IsNaN(h) || math.IsInf(h, 0) || h < 0 {
		h = 0
	}
	n.ensureInter().lineHeight = h
	if n.engine != nil {
		n.engine.markNodeLayout(n, false)
		n.engine.invalidateNow()
	}
	return n
}

// LetterSpacing sets extra character tracking in points for Text, Button and
// Wrap labels (0 restores default spacing). Tracked width is included in text
// measurement alignment and drawn OpText letter spacing; for Wrap the line-break
// positions themselves are computed without extra tracking, so leave extra
// width or explicit Width when tracking is large. TextArea line breaking and
// caret metrics do not apply LetterSpacing.
func (n *Node) LetterSpacing(pt float64) *Node {
	if n == nil {
		return n
	}
	if math.IsNaN(pt) || math.IsInf(pt, 0) {
		return n
	}
	n.ensureInter().letterSpacing = pt
	if n.engine != nil {
		n.engine.markNodeLayout(n, false)
		n.engine.invalidateNow()
	}
	return n
}

func (n *Node) letterSpacing() float64 {
	if n == nil || n.inter == nil {
		return 0
	}
	return n.inter.letterSpacing
}

func measureTracked(text string, m TextMetrics, ls float64) TextMetrics {
	if ls != 0 {
		n := utf8.RuneCountInString(text)
		if n > 1 {
			m.Width += float64(n-1) * ls
		}
	}
	return m
}

// Fit sets the ImageFit scaling mode on an ImageView or image-backed Icon node
// (default FitContain).
func (n *Node) Fit(fit ImageFit) *Node {
	if n == nil {
		return n
	}
	inter := n.ensureInter()
	inter.imgFit = fit
	inter.imgFitSet = true
	n.paintChanged()
	return n
}

// Smoothing sets image sampling interpolation quality on an ImageView or
// image-backed Icon node (SmoothAuto default).
func (n *Node) Smoothing(s ImageSmoothing) *Node {
	if n == nil {
		return n
	}
	inter := n.ensureInter()
	inter.imgSmoothing = s
	inter.imgSmoothingSet = true
	n.paintChanged()
	return n
}

func (n *Node) imageDrawParams() (ImageFit, ImageSmoothing) {
	fit, sm := FitContain, SmoothAuto
	if n != nil && n.inter != nil {
		if n.inter.imgFitSet {
			fit = n.inter.imgFit
		}
		if n.inter.imgSmoothingSet {
			sm = n.inter.imgSmoothing
		}
	}
	return fit, sm
}

// Icon creates a minimal icon component backed by either a precompiled Path
// or an *Image (no runtime SVG parsing or network loading). A Path icon fills
// the path in its own coordinate units with the node's resolved Foreground
// color (theme foreground by default, or Foreground(...)), so it follows theme
// and hover/StyleWhen color overrides. An *Image icon draws the image with
// FitContain. Default size is 20x20 points for a Path (or the size argument if
// given), and the image's natural pixel size for an *Image (or square size).
// Unsupported src types panic.
func Icon(src any, size ...float64) *Node {
	n := newElement(kindBox)
	switch v := src.(type) {
	case Path:
		sz := 20.0
		if len(size) > 0 && size[0] > 0 {
			sz = size[0]
		}
		n.Width(sz).Height(sz)
		n.ensureInter().drawFn = func(c *Canvas, r Rect) {
			fg := n.st.Foreground
			if n.effectiveDisabled() {
				fg = n.resolvedTheme().Muted
			}
			// Path geometry is authored in its own local coordinate space; translate
			// by the icon's content rect origin so icons at non-zero layout positions
			// draw inside their node box instead of screen (0, 0).
			c.PushTransform(Translate(r.X, r.Y))
			c.FillPath(v, fg)
			c.PopTransform()
		}
	case *Image:
		if v == nil {
			panic("ui: Icon requires a non-nil *Image")
		}
		w, h := float64(v.Width()), float64(v.Height())
		if len(size) > 0 && size[0] > 0 {
			w, h = size[0], size[0]
		}
		n.Width(w).Height(h)
		n.ensureInter().drawFn = func(c *Canvas, r Rect) {
			fit, sm := n.imageDrawParams()
			c.DrawImageSmoothing(v, r, fit, sm, n.st.Radius)
		}
	default:
		panic(fmt.Sprintf("ui: Icon expects a Path or *Image, got %T", src))
	}
	return n
}

// ImageView creates a widget drawing img scaled into the node's content
// rectangle (natural size img.Width x img.Height unless Width/Height set),
// using FitContain by default (override with .Fit), SmoothAuto (override with
// .Smoothing) and optional corner clipping via .Radius. Network URLs are not
// loaded here: download bytes in an application Async and decode with LoadImage
// on a background goroutine, then assign the *Image on the main thread.
func ImageView(img *Image) *Node {
	n := newElement(kindBox)
	w, h := 0.0, 0.0
	if img != nil {
		w, h = float64(img.Width()), float64(img.Height())
	}
	n.Width(w).Height(h)
	n.ensureInter().drawFn = func(c *Canvas, r Rect) {
		fit, sm := n.imageDrawParams()
		c.DrawImageSmoothing(img, r, fit, sm, n.st.Radius)
	}
	return n
}
