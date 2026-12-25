package ui

// Experimental: not covered by the 1.0 frozen API contract.
//
// PopoverPlacement selects which side of the anchor a Popover prefers.
type PopoverPlacement uint8

// Experimental: not covered by the 1.0 frozen API contract.
//
// Popover placements relative to the anchor node. If space is insufficient on
// the preferred side and the opposite side fits, placement flips to the opposite
// side and is clamped to window bounds.
const (
	PopoverBottom PopoverPlacement = iota
	PopoverTop
	PopoverLeft
	PopoverRight
)

// Experimental: not covered by the 1.0 frozen API contract.
//
// PopoverCloseReason explains why a Popover closed.
type PopoverCloseReason uint8

// Experimental: not covered by the 1.0 frozen API contract.
//
// Popover close reasons reported to PopoverOptions.OnClose.
const (
	PopoverClosedProgrammatic PopoverCloseReason = iota
	PopoverClosedOutsidePress
	PopoverClosedEscape
	PopoverClosedAnchorGone
)

// Experimental: not covered by the 1.0 frozen API contract.
//
// PopoverOptions configures a non-modal Popover mounted with (*Node).Popover.
type PopoverOptions struct {
	// Placement is the preferred side of the anchor (default PopoverBottom).
	Placement PopoverPlacement
	// Width is the panel width in points (<= 0 defaults to 260). Height, when > 0,
	// fixes the panel height (<= 0 measures natural content height at that width).
	Width, Height float64
	// Offset is the gap in points between anchor and panel (0 defaults to 6).
	Offset float64
	// DisableOutsideClose keeps the popover open on presses outside panel/anchor.
	DisableOutsideClose bool
	// DisableEscapeClose keeps the popover open on Escape.
	DisableEscapeClose bool
	// OnClose runs at most once per opened instance after open has been updated.
	OnClose func(reason PopoverCloseReason)
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// Popover binds a non-modal floating panel anchored to n and scoped to n.owner.
// When open is true the panel is placed according to Placement, Width, Height
// and Offset and never escapes the window bounds.
//
// Behavior contract:
//   - Non-modal: presses outside both panel and anchor close it with
//     PopoverClosedOutsidePress unless DisableOutsideClose; that press still
//     reaches underlying page controls. Pressing the anchor or panel never
//     triggers outside close, so an anchor onClick that toggles open never sees
//     a close-then-reopen race.
//   - Escape closes it with PopoverClosedEscape unless DisableEscapeClose (after
//     higher non-passthrough overlays above it in the stack). Window focus loss
//     closes it (dismissOnBlur) with PopoverClosedProgrammatic.
//   - External open.Set(false) closes with PopoverClosedProgrammatic. Every user
//     or external close except PopoverClosedAnchorGone writes open back to false.
//   - If the anchor is removed or disabled (or n.owner is disposed) the overlay
//     closes with PopoverClosedAnchorGone without writing open. OnClose runs
//     exactly once per opened instance and content's OnCleanup always runs.
//   - content runs once per opened instance; unrelated signal changes do not
//     rebuild it. Call on the UI thread.
func (n *Node) Popover(open *Signal[bool], opts PopoverOptions, content func()) *Node {
	if n == nil || open == nil || content == nil {
		return n
	}
	e := n.engine
	if e == nil || n.owner == nil {
		return n
	}
	ctrl := &popoverController{host: n, e: e, open: open, opts: opts, content: content}

	prevCtx := captureContext()
	currentOwner = n.owner
	curEngine = e
	defer prevCtx.restore()

	derivedEffect(func() {
		wantOpen := open.Get()
		untracked(func() {
			if wantOpen {
				if ctrl.panel == nil || !e.isOverlayOpen(ctrl.panel) {
					ctrl.mount()
				}
			} else if ctrl.panel != nil {
				ctrl.dismiss(overlayDismissProgrammatic)
			}
		})
	})
	return n
}

type popoverController struct {
	host    *Node
	e       *Engine
	open    *Signal[bool]
	opts    PopoverOptions
	content func()
	panel   *Node
	body    *Node
}

func (c *popoverController) dismiss(r overlayDismissReason) {
	if c.panel != nil && c.e.isOverlayOpen(c.panel) {
		c.e.dismissOverlay(c.panel, r)
	}
	c.panel = nil
}

func (c *popoverController) mount() {
	e := c.e
	n := c.host
	open := c.open
	opts := c.opts

	position := func(anchor Rect, winW, winH float64, panel *Node) Rect {
		w := opts.Width
		if w <= 0 {
			w = 260
		}
		w = clamp(w, 0, max(0, winW))
		h := opts.Height
		if h <= 0 && c.body != nil {
			// Measure natural content height at the exact inner content width that
			// placeChildren will assign, so the panel wraps content without clipping.
			innerW := max(0, w-panel.padX())
			nat := e.measure(c.body, innerW, unconstrainedMain)
			h = nat.H + panel.padY()
		} else if h <= 0 {
			h = 0
		}
		h = clamp(h, 0, max(0, winH))
		gap := opts.Offset
		if gap == 0 {
			gap = 6
		}
		return placePopover(opts.Placement, anchor, w, h, gap, winW, winH)
	}
	onDismiss := func(r overlayDismissReason) {
		c.panel = nil
		c.body = nil
		var pub PopoverCloseReason
		switch r {
		case overlayDismissOutsidePress:
			pub = PopoverClosedOutsidePress
		case overlayDismissEscape:
			pub = PopoverClosedEscape
		case overlayDismissAnchorGone:
			pub = PopoverClosedAnchorGone
		default:
			pub = PopoverClosedProgrammatic
		}
		if r != overlayDismissAnchorGone && open.Peek() {
			open.Set(false)
		}
		if opts.OnClose != nil {
			opts.OnClose(pub)
		}
	}
	build := func() {
		th := n.resolvedTheme()
		panel := Column().Background(ThemeSurface).Border(1, ThemeBorder).
			Radius(th.Metrics.RadiusLarge).Pad(12).Align(AlignStretch)
		panel.Key("ui-popover-panel")
		c.panel = panel
		panel.Children(func() {
			body := Column().Align(AlignStretch).Gap(6)
			c.body = body
			body.Children(func() {
				untracked(c.content)
			})
		})
	}

	p := e.mountOverlay(n, n.owner, position, onDismiss, build)
	if p == nil {
		c.body = nil
		return
	}
	c.panel = p
	if entry := p.inter.overlayEntry; entry != nil {
		entry.modal = false
		entry.dismissOnOutside = !opts.DisableOutsideClose
		entry.dismissOnEscape = !opts.DisableEscapeClose
		entry.dismissOnBlur = true
	}
	e.markLayoutDirty()
	e.invalidateNow()
}

// placePopover computes a window-clamped frame on the preferred side of anchor,
// flipping to the opposite side when the preferred side does not fit and the
// opposite side does.
func placePopover(placement PopoverPlacement, anchor Rect, w, h, gap, winW, winH float64) Rect {
	w = clamp(w, 0, max(0, winW))
	h = clamp(h, 0, max(0, winH))
	x, y := 0.0, 0.0
	switch placement {
	case PopoverTop:
		x = anchor.X + (anchor.W-w)/2
		y = anchor.Y - gap - h
		if y < 0 && anchor.Y+anchor.H+gap+h <= winH {
			y = anchor.Y + anchor.H + gap
		}
	case PopoverLeft:
		x = anchor.X - gap - w
		y = anchor.Y + (anchor.H-h)/2
		if x < 0 && anchor.X+anchor.W+gap+w <= winW {
			x = anchor.X + anchor.W + gap
		}
	case PopoverRight:
		x = anchor.X + anchor.W + gap
		y = anchor.Y + (anchor.H-h)/2
		if x+w > winW && anchor.X-gap-w >= 0 {
			x = anchor.X - gap - w
		}
	default: // PopoverBottom
		x = anchor.X + (anchor.W-w)/2
		y = anchor.Y + anchor.H + gap
		if y+h > winH && anchor.Y-gap-h >= 0 {
			y = anchor.Y - gap - h
		}
	}
	x = clamp(x, 0, max(0, winW-w))
	y = clamp(y, 0, max(0, winH-h))
	return Rect{X: x, Y: y, W: w, H: h}
}
