package ui

import (
	"fmt"
	"strings"
)

const (
	comboArrowZone   = 24.0
	comboPanelPad    = 4.0
	comboMaxVisible  = 7
	comboMinPopupW   = 160.0
	comboPopupGap    = 4.0
	comboFallbackRow = 30.0
)

type comboItem struct {
	idx   int
	label string
}

type comboController struct {
	n             *Node
	sel           *Signal[string]
	filterSig     *Signal[string]
	filteredSig   *Signal[[]comboItem]
	hi            *Signal[int]
	options       []string
	filtered      []comboItem
	open          bool
	committing    bool
	syncingFilter bool
	skipFilterSet bool
	skipFilterFor string
	panel         *Node
	list          *Node
	emptyHint     *Node
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// Combobox is a single-choice, type-to-filter text input with a virtualized
// window-level dropdown. options accepts []string, *Signal[[]string],
// *Memo[[]string], or func() []string. The input starts with selected's text
// (or "") and external unmatched strings are displayed verbatim. Selecting an
// option writes its label into selected and into the input text; dismissing
// without committing restores the input text to selected.
func Combobox(options any, selected *Signal[string]) *Node {
	sel := selected
	if sel == nil {
		sel = NewSignal("")
	}
	filterSig := NewSignal(sel.Peek())
	n := TextInput(filterSig)
	n.st.PaddingRight = 24

	c := &comboController{
		n:         n,
		sel:       sel,
		filterSig: filterSig,
		filteredSig: NewSignalFunc[[]comboItem](
			[]comboItem{}, nil),
		hi: NewSignal(-1),
	}
	c.setOptionsSlice(optionsSliceSnapshot(options, func(opts []string) {
		c.setOptionsSlice(opts)
	}, n))

	n.ensureInter().widgetState = c

	// Initial chevron paint and chevron-only hit zone on the right side.
	n.DrawOver(func(cv *Canvas, _ Rect) {
		cx := n.abs.X + n.abs.W - 12
		cy := n.abs.Y + n.abs.H/2
		var p Path
		if c.open {
			p = Path{}.MoveTo(cx-4, cy+2).LineTo(cx, cy-2).LineTo(cx+4, cy+2)
		} else {
			p = Path{}.MoveTo(cx-4, cy-2).LineTo(cx, cy+2).LineTo(cx+4, cy-2)
		}
		cv.StrokePath(p, 1.5, n.resolvedTheme().Muted)
	})
	n.OnPointerDown(func(pe PointerEvent) bool {
		if n.effectiveDisabled() {
			return false
		}
		if pe.LocalX >= n.abs.W-comboArrowZone {
			if c.open {
				c.closeDropdown()
			} else {
				c.openDropdown(false, -1)
			}
			n.RequestFocus()
			return true
		}
		return false
	})
	n.OnKey(func(ev KeyEvent) bool {
		if n.effectiveDisabled() {
			return false
		}
		switch ev.Key {
		case "Escape":
			if c.open {
				c.closeDropdown()
				return true
			}
			return false
		case "Down":
			if !c.open {
				c.openDropdown(false, -1)
				return true
			}
			items := c.filtered
			if len(items) > 0 && c.list != nil {
				next := max(0, min(c.hi.Peek()+1, len(items)-1))
				c.hi.Set(next)
				c.n.engine.ensureLayout()
				c.list.EnsureVisible(next)
			}
			return true
		case "Up":
			if !c.open {
				c.openDropdown(false, -1)
				return true
			}
			items := c.filtered
			if len(items) > 0 && c.list != nil {
				prev := max(0, c.hi.Peek()-1)
				c.hi.Set(prev)
				c.n.engine.ensureLayout()
				c.list.EnsureVisible(prev)
			}
			return true
		case "Enter":
			c.handleEnter()
			if n.onSubmit != nil {
				n.onSubmit()
			}
			return true
		}
		return false
	})

	// Long-lived controller bindings belong to the input's owner so they are
	// torn down together with the Combobox (for example inside Show).
	prev := captureContext()
	currentOwner = n.owner
	curEngine = n.engine
	defer prev.restore()

	firstFilter := true
	derivedEffect(func() {
		q := filterSig.Get()
		if firstFilter {
			firstFilter = false
			return
		}
		if c.skipFilterSet {
			match := q == c.skipFilterFor
			c.skipFilterSet = false
			if match {
				return
			}
		}
		if c.syncingFilter {
			return
		}
		untracked(func() {
			if n.effectiveDisabled() || n.detached {
				return
			}
			c.applyFilter(q)
			if !c.open {
				c.openDropdown(true, -1)
				return
			}
			hi := -1
			if len(c.filtered) > 0 {
				hi = 0
			}
			c.hi.Set(hi)
			c.syncListMetrics()
			if c.panel != nil {
				c.panel.layoutDirty = true
			}
			if c.n.engine != nil {
				c.n.engine.ensureLayout()
				if c.list != nil {
					c.list.ScrollToIndex(0)
					if hi >= 0 {
						c.list.EnsureVisible(hi)
					}
				}
			}
			n.paintChanged()
		})
	})

	derivedEffect(func() {
		s := sel.Get()
		if !c.open && !c.committing {
			untracked(func() {
				c.setFilterText(s)
			})
		}
	})
	return n
}

// optionsSliceSnapshot parses the supported options inputs. Reactive sources
// push subsequent snapshots through onUpdate (which must not be called during
// the initial synchronous Effect pass — the initial return value handles that).
func optionsSliceSnapshot(options any, onUpdate func([]string), n *Node) []string {
	switch x := options.(type) {
	case nil:
		return nil
	case []string:
		return append([]string(nil), x...)
	case *Signal[[]string]:
		var initial []string
		first := true
		prev := captureContext()
		currentOwner = n.owner
		curEngine = n.engine
		NewEffect(func() {
			opts := x.Get()
			if first {
				first = false
				initial = append([]string(nil), opts...)
				return
			}
			untracked(func() { onUpdate(opts) })
		})
		prev.restore()
		return initial
	case *Memo[[]string]:
		var initial []string
		first := true
		prev := captureContext()
		currentOwner = n.owner
		curEngine = n.engine
		NewEffect(func() {
			opts := x.Get()
			if first {
				first = false
				initial = append([]string(nil), opts...)
				return
			}
			untracked(func() { onUpdate(opts) })
		})
		prev.restore()
		return initial
	case func() []string:
		var initial []string
		first := true
		prev := captureContext()
		currentOwner = n.owner
		curEngine = n.engine
		NewEffect(func() {
			opts := x()
			if first {
				first = false
				initial = append([]string(nil), opts...)
				return
			}
			untracked(func() { onUpdate(opts) })
		})
		prev.restore()
		return initial
	default:
		panic(fmt.Sprintf("ui: options: unsupported value type %T (want []string, *Signal[[]string], *Memo[[]string], or func() []string)", options))
	}
}

func (c *comboController) setOptionsSlice(opts []string) {
	c.options = append([]string(nil), opts...)
	if c.open {
		q := c.filterSig.Peek()
		if q == c.sel.Peek() {
			q = ""
		}
		c.applyFilter(q)
		c.syncListMetrics()
	}
}

func (c *comboController) rowHeight() float64 {
	th := c.n.resolvedTheme()
	if th != nil && th.Metrics.RowHeight > 0 {
		return th.Metrics.RowHeight
	}
	return comboFallbackRow
}

func (c *comboController) applyFilter(query string) {
	q := strings.ToLower(query)
	items := make([]comboItem, 0, len(c.options))
	for i, label := range c.options {
		if q == "" || strings.Contains(strings.ToLower(label), q) {
			items = append(items, comboItem{idx: i, label: label})
		}
	}
	c.filtered = items
	c.filteredSig.Set(items)
}

func (c *comboController) filteredSnapshot() []comboItem {
	return c.filteredSig.Get()
}

func (c *comboController) setFilterText(s string) {
	// Signal.Set inside a reactive Effect can defer subscriber runs until the
	// outer flush finishes, so remember the exact text to skip instead of
	// relying solely on the transient syncingFilter flag.
	c.syncingFilter = true
	c.skipFilterSet = true
	c.skipFilterFor = s
	c.filterSig.Set(s)
	c.syncingFilter = false
}

func (c *comboController) selectedOrDefaultHi() int {
	sel := c.sel.Peek()
	for i, it := range c.filtered {
		if it.label == sel {
			return i
		}
	}
	if len(c.filtered) == 0 {
		return -1
	}
	return 0
}

func (c *comboController) handleEnter() {
	if c.open {
		items := c.filtered
		h := c.hi.Peek()
		if h >= 0 && h < len(items) {
			c.commit(items[h].label)
		} else if label, ok := c.exactMatch(c.filterSig.Peek()); ok {
			c.commit(label)
		} else {
			c.closeDropdown()
		}
		return
	}
	if label, ok := c.exactMatch(c.filterSig.Peek()); ok {
		c.commit(label)
	}
}

func (c *comboController) exactMatch(text string) (string, bool) {
	for _, label := range c.options {
		if strings.EqualFold(label, text) {
			return label, true
		}
	}
	return "", false
}

func (c *comboController) commit(label string) {
	e := c.n.engine
	c.committing = true
	c.sel.Set(label)
	c.setFilterText(label)
	if c.panel != nil && e != nil {
		e.dismissOverlay(c.panel, overlayDismissProgrammatic)
	}
	c.committing = false
	c.n.paintChanged()
	if !c.n.detached && !c.n.effectiveDisabled() {
		c.n.RequestFocus()
	}
}

func (c *comboController) closeDropdown() {
	if c.panel != nil && c.n.engine != nil {
		c.n.engine.dismissOverlay(c.panel, overlayDismissProgrammatic)
	}
}

func (c *comboController) onOverlayDismiss(_ overlayDismissReason) {
	c.open = false
	c.panel = nil
	c.list = nil
	c.emptyHint = nil
	c.hi.Set(-1)
	if !c.committing {
		c.setFilterText(c.sel.Peek())
	}
	c.n.paintChanged()
}

// openDropdown opens the dropdown. When byInput is false, the list initially
// shows every option (the input holds the current value or closed text) and hi
// is set to initialHi (falling back to selected-or-0 when negative). When
// byInput is true, the current input text is used as the filter query without
// overwriting the input, and initialHi (clamped) is used as highlight.
func (c *comboController) openDropdown(byInput bool, initialHi int) {
	n := c.n
	e := n.engine
	if e == nil || e.closed.Load() || n.detached || n.effectiveDisabled() {
		return
	}
	if c.open {
		return
	}
	if byInput {
		c.applyFilter(c.filterSig.Peek())
	} else {
		c.applyFilter("")
	}
	hi := initialHi
	if !byInput && hi < 0 {
		hi = c.selectedOrDefaultHi()
	}
	if len(c.filtered) == 0 {
		hi = -1
	} else if hi < 0 {
		hi = 0
	}
	c.hi.Set(hi)
	c.open = true
	n.paintChanged()

	th := n.resolvedTheme()
	radius := th.Metrics.RadiusLarge

	position := func(anchor Rect, winW, winH float64, panel *Node) Rect {
		c.syncListMetrics()
		w := max(anchor.W, comboMinPopupW)
		if w > winW {
			w = max(0, winW)
		}
		rh := c.rowHeight()
		contentH := float64(min(len(c.filtered), comboMaxVisible)) * rh
		if len(c.filtered) == 0 {
			contentH = rh
		}
		totalH := contentH + 2*comboPanelPad + 2*panel.st.BorderWidth
		return placeBelowAnchor(anchor, w, totalH, comboPopupGap, winW, winH)
	}
	build := func() {
		panel := Column()
		panel.st.Gap = 0
		panel.st.PaddingLeft, panel.st.PaddingRight = comboPanelPad, comboPanelPad
		panel.st.PaddingTop, panel.st.PaddingBottom = comboPanelPad, comboPanelPad
		panel.st.Radius = radius
		panel.ensureInter().roles.radiusLarge = true
		panel.Background(ThemeSurface).Border(1, ThemeBorder)
		c.panel = panel
		panel.Children(func() {
			list := List(c.filteredSig, func(it comboItem) int { return it.idx }, func(r ListRow[comboItem]) {
				rowBox := Row().FillWidth().Align(AlignCenter)
				rowBox.st.PaddingLeft, rowBox.st.PaddingRight = 8, 8
				rowBox.Children(func() {
					Text(func() string { return r.Item().label }).Foreground(ThemeText)
				})
				rowBox.OnPointerDown(func(pe PointerEvent) bool {
					if n.effectiveDisabled() || !c.open {
						return false
					}
					c.commit(r.Item().label)
					return true
				})
			})
			list.FillWidth().Selection(c.hi)
			c.list = list
			c.syncListMetrics()
			Show(func() bool { return len(c.filteredSnapshot()) == 0 }, func() {
				hint := Text("No matches").Foreground(ThemeMuted)
				hint.st.Height = Dim{Mode: DimFixed, Value: c.rowHeight()}
				hint.st.PaddingLeft = 8
				c.emptyHint = hint
			})
		})
	}
	p := e.mountOverlay(n, n.owner, position, c.onOverlayDismiss, build)
	if p == nil {
		c.open = false
		c.panel = nil
		c.list = nil
		return
	}
	c.panel = p
	c.syncListMetrics()
	e.ensureLayout()
	if c.list != nil && hi >= 0 {
		c.list.EnsureVisible(hi)
	}
}

// syncListMetrics pushes controller-computed viewport heights directly into
// layout fields without setting signals. Must not call Signal.Set from layout.
func (c *comboController) syncListMetrics() {
	if c.list == nil {
		return
	}
	rh := c.rowHeight()
	if ls := c.list.listData(); ls != nil && ls.rowHeightValue() != rh {
		c.list.RowHeight(rh)
	}
	listH := float64(min(len(c.filtered), comboMaxVisible)) * rh
	if len(c.filtered) == 0 {
		listH = 0
	}
	c.list.st.Height = Dim{Mode: DimFixed, Value: listH}
	c.list.layoutDirty = true
	if c.emptyHint != nil {
		c.emptyHint.st.Height = Dim{Mode: DimFixed, Value: rh}
	}
	if c.panel != nil {
		c.panel.layoutDirty = true
	}
}
