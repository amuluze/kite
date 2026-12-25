package ui

// Experimental: not covered by the 1.0 frozen API contract.
//
// DialogCloseReason explains why a Dialog closed.
type DialogCloseReason uint8

// Experimental: not covered by the 1.0 frozen API contract.
//
// Dialog close reasons reported to DialogOptions.OnClose.
const (
	// DialogClosedProgrammatic: closed by external open.Set(false), the close button, or window/engine teardown.
	DialogClosedProgrammatic DialogCloseReason = iota
	// DialogClosedEscape: closed by pressing Escape (unless DisableEscape).
	DialogClosedEscape
	// DialogClosedScrim: closed by pressing the scrim outside the card (requires CloseOnScrim).
	DialogClosedScrim
	// DialogClosedOwnerDisposed: closed because the host node's owner scope or engine was disposed.
	DialogClosedOwnerDisposed
)

// Experimental: not covered by the 1.0 frozen API contract.
//
// DialogOptions configures a modal Dialog mounted with (*Node).Dialog.
type DialogOptions struct {
	// Title is rendered in the header row when non-empty.
	Title string
	// Width is the card width in points (<= 0 defaults to 440); Height, when > 0,
	// fixes the card height (<= 0 sizes the card to its natural content height).
	Width, Height float64
	// DisableEscape prevents Escape from closing the dialog.
	DisableEscape bool
	// CloseOnScrim closes the dialog when pressing the dimmed scrim outside the card
	// (default false: scrim presses are swallowed without closing).
	CloseOnScrim bool
	// HideCloseButton hides the header close button (Title still renders when non-empty).
	HideCloseButton bool
	// OnClose runs at most once per opened instance after open has been updated.
	OnClose func(reason DialogCloseReason)
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// Dialog binds a window-level modal dialog to open on this node's owner scope.
// When open is true a full-window modal panel is mounted above all page content
// and centers a card of Width (default 440) and natural or fixed Height.
//
// Behavior contract:
//   - Escape closes the topmost dialog unless DisableEscape; window focus loss
//     never closes it. The close button carries Key "ui-dialog-close" and closes
//     with DialogClosedProgrammatic.
//   - Pressing outside the card swallows the press so background controls never
//     receive it; it also closes the dialog with DialogClosedScrim only when
//     CloseOnScrim is true. Pressing the card itself never triggers scrim close.
//   - Tab and Shift+Tab cycle focus only within the topmost open modal dialog;
//     opening records the previously focused node and focuses the first
//     focusable inside the card (or the card itself). On close, focus returns
//     to the recorded node when it is still attached, enabled and no other modal
//     remains open.
//   - External open.Set(false), Escape, scrim and the close button write open
//     back to false (already false for external Set) and call opts.OnClose once.
//     Disposing the host owner (for example a Show branch switch or parent scope
//     disposal) closes the overlay with DialogClosedOwnerDisposed and skips
//     writing open. Engine.Close tears down overlays with
//     DialogClosedProgrammatic. In every case OnClose and content's OnCleanup
//     callbacks run once.
//   - content runs once per opened instance inside the overlay's owner scope;
//     unrelated signal updates never rebuild it. Call on the UI thread.
func (n *Node) Dialog(open *Signal[bool], opts DialogOptions, content func()) *Node {
	if n == nil || open == nil || content == nil {
		return n
	}
	e := n.engine
	if e == nil || n.owner == nil {
		return n
	}
	ctrl := &dialogController{host: n, e: e, open: open, opts: opts, content: content}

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

type dialogController struct {
	host    *Node
	e       *Engine
	open    *Signal[bool]
	opts    DialogOptions
	content func()
	panel   *Node
}

func (d *dialogController) dismiss(r overlayDismissReason) {
	if d.panel != nil && d.e.isOverlayOpen(d.panel) {
		d.e.dismissOverlay(d.panel, r)
	}
	d.panel = nil
}

func (d *dialogController) mount() {
	e := d.e
	n := d.host
	open := d.open
	opts := d.opts
	prevFocus := e.focused

	var card *Node
	position := func(_ Rect, winW, winH float64, _ *Node) Rect {
		return Rect{X: 0, Y: 0, W: max(0, winW), H: max(0, winH)}
	}
	onDismiss := func(r overlayDismissReason) {
		d.panel = nil
		var pub DialogCloseReason
		switch r {
		case overlayDismissEscape:
			pub = DialogClosedEscape
		case overlayDismissOutsidePress:
			pub = DialogClosedScrim
		case overlayDismissAnchorGone:
			pub = DialogClosedOwnerDisposed
		default:
			pub = DialogClosedProgrammatic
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
		radius := th.Metrics.RadiusLarge
		w := opts.Width
		if w <= 0 {
			w = 440
		}
		root := Column()
		root.Background(RGBA(0, 0, 0, 90)).Align(AlignCenter).Justify(JustifyCenter)
		root.Key("ui-dialog-scrim")
		root.OnPointerDown(func(pe PointerEvent) bool {
			if card != nil && !e.nodeContainsViewPoint(card, pe.X, pe.Y) {
				if opts.CloseOnScrim {
					d.dismiss(overlayDismissOutsidePress)
				}
				return true
			}
			return false
		})
		root.Children(func() {
			card = Column()
			card.Background(ThemeSurface).Border(1, ThemeBorder).Radius(radius).
				Width(w).Pad(16).Gap(12).Align(AlignStretch).Focusable().Key("ui-dialog-card")
			if opts.Height > 0 {
				card.Height(opts.Height)
			}
			card.Children(func() {
				if opts.Title != "" {
					header := Row().FillWidth().Align(AlignCenter).Gap(8)
					header.Children(func() {
						Text(opts.Title).Bold().FontSize(max(15, th.Metrics.FontSizeBody+2)).
							Foreground(ThemeText).Key("ui-dialog-title")
						Spacer()
						if !opts.HideCloseButton {
							Button("✕").Key("ui-dialog-close").PadXY(10, 3).
								OnClick(func() { d.dismiss(overlayDismissProgrammatic) })
						}
					})
				}
				body := Column().FillWidth().Align(AlignStretch).Gap(8)
				body.Children(func() {
					untracked(d.content)
				})
			})
		})
	}

	p := e.mountOverlay(nil, n.owner, position, onDismiss, build)
	if p == nil {
		return
	}
	d.panel = p
	if entry := p.inter.overlayEntry; entry != nil {
		entry.modal = true
		entry.dismissOnOutside = false
		entry.dismissOnEscape = !opts.DisableEscape
		entry.dismissOnBlur = false
		entry.restoreFocus = prevFocus
	}
	if target := firstDialogFocusable(card); target != nil {
		e.setFocused(target)
	}
	e.markLayoutDirty()
	e.invalidateNow()
}

func firstDialogFocusable(card *Node) *Node {
	if card == nil || card.detached {
		return nil
	}
	var found *Node
	traverseVisible(card, nil, func(n *Node) {
		if found == nil && n != card && n.focusable() && !isDisposed(n) {
			found = n
		}
	})
	if found != nil {
		return found
	}
	return card
}
