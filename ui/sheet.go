package ui

// SheetPlacement selects which window edge a modal Sheet docks to.
type SheetPlacement uint8

const (
	// SheetRight docks the sheet to the right edge (default).
	SheetRight SheetPlacement = iota
	// SheetLeft docks the sheet to the left edge.
	SheetLeft
	// SheetTop docks the sheet to the top edge.
	SheetTop
	// SheetBottom docks the sheet to the bottom edge.
	SheetBottom
)

// SheetOptions configures a modal edge sheet mounted with
// (*Node).Sheet or (*Node).Drawer.
type SheetOptions struct {
	// Placement selects the window edge; zero defaults to SheetRight (Sheet)
	// or SheetBottom (Drawer).
	Placement SheetPlacement
	// Title renders in the header row when non-empty.
	Title string
	// Width is the card width for left/right sheets (<= 0 defaults to 360).
	Width float64
	// Height is the card height for top/bottom sheets (<= 0 defaults to 320).
	Height float64
	// DisableEscape prevents Escape from closing the sheet.
	DisableEscape bool
	// CloseOnScrim closes the sheet when pressing the dimmed area outside it
	// (default false: scrim presses are swallowed without closing).
	CloseOnScrim bool
	// HideCloseButton hides the header close button.
	HideCloseButton bool
	// OnClose runs at most once per opened instance after open has been updated.
	OnClose func(reason DialogCloseReason)
}

// Sheet binds a modal window-edge sheet to open on n's owner
// scope. It shares the modal overlay focus trap, Escape, scrim, focus-restore
// and owner-disposal semantics of Dialog, while placing the card on the chosen
// window edge instead of centering it.
func (n *Node) Sheet(open *Signal[bool], opts SheetOptions, content func()) *Node {
	return n.edgeSheet(open, opts, content)
}

// Drawer binds a bottom-edge modal sheet to open on n's owner
// scope. It is the bottom-edge variant of Sheet for callers that want a drawer
// presentation; other edge placements are available through Sheet.
func (n *Node) Drawer(open *Signal[bool], opts SheetOptions, content func()) *Node {
	opts.Placement = SheetBottom
	return n.edgeSheet(open, opts, content)
}

func (n *Node) edgeSheet(open *Signal[bool], opts SheetOptions, content func()) *Node {
	if n == nil || open == nil || content == nil {
		return n
	}
	e := n.engine
	if e == nil || n.owner == nil {
		return n
	}
	ctrl := &sheetController{host: n, e: e, open: open, opts: opts, content: content}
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

type sheetController struct {
	host    *Node
	e       *Engine
	open    *Signal[bool]
	opts    SheetOptions
	content func()
	panel   *Node
}

func (s *sheetController) dismiss(r overlayDismissReason) {
	if s.panel != nil && s.e.isOverlayOpen(s.panel) {
		s.e.dismissOverlay(s.panel, r)
	}
	s.panel = nil
}

func (s *sheetController) mount() {
	e := s.e
	n := s.host
	open := s.open
	opts := s.opts
	prevFocus := e.focused

	var card *Node
	position := func(_ Rect, winW, winH float64, _ *Node) Rect {
		return Rect{X: 0, Y: 0, W: max(0, winW), H: max(0, winH)}
	}
	onDismiss := func(r overlayDismissReason) {
		s.panel = nil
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
		w := opts.Width
		if w <= 0 {
			w = 360
		}
		h := opts.Height
		if h <= 0 {
			h = 320
		}
		rightOrLeft := opts.Placement == SheetRight || opts.Placement == SheetLeft
		root := Column()
		root.Background(RGBA(0, 0, 0, 90))
		root.Key("ui-sheet-scrim")
		switch opts.Placement {
		case SheetLeft:
			root.Align(AlignStart).Justify(JustifyStart)
		case SheetRight:
			root.Align(AlignEnd).Justify(JustifyStart)
		case SheetTop:
			root.Align(AlignStretch).Justify(JustifyStart)
		case SheetBottom:
			root.Align(AlignStretch).Justify(JustifyEnd)
		}
		root.OnPointerDown(func(pe PointerEvent) bool {
			if card != nil && !e.nodeContainsViewPoint(card, pe.X, pe.Y) {
				if opts.CloseOnScrim {
					s.dismiss(overlayDismissOutsidePress)
				}
				return true
			}
			return false
		})
		root.Children(func() {
			card = Column()
			card.Background(ThemeSurface).Border(1, ThemeBorder).Radius(th.Metrics.RadiusLarge).
				Pad(16).Gap(12).Align(AlignStretch).Focusable().Key("ui-sheet-card")
			if rightOrLeft {
				card.Width(w).FillHeight()
			} else {
				card.Height(h).FillWidth()
			}
			card.Children(func() {
				if opts.Title != "" || !opts.HideCloseButton {
					header := Row().FillWidth().Align(AlignCenter).Gap(8)
					header.Children(func() {
						if opts.Title != "" {
							Text(opts.Title).Bold().FontSize(max(15, th.Metrics.FontSizeBody+2)).
								Foreground(ThemeText).Key("ui-sheet-title")
						}
						Spacer()
						if !opts.HideCloseButton {
							Button("✕").Key("ui-sheet-close").PadXY(10, 3).
								OnClick(func() { s.dismiss(overlayDismissProgrammatic) })
						}
					})
				}
				body := Column().FillWidth().Align(AlignStretch).Gap(8)
				if rightOrLeft {
					body.Grow(1)
				}
				body.Children(func() {
					untracked(s.content)
				})
			})
		})
	}

	p := e.mountOverlay(nil, n.owner, position, onDismiss, build)
	if p == nil {
		return
	}
	s.panel = p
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
