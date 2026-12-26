package ui

import "sort"

// Condition is a node-dependent reactive predicate accepted by StyleWhen (and
// Disabled). Its body should read reactive sources such as Node signals (via
// Hovered(), Pressed(), Focused()) or Signals/Memos so Bind tracks them.
type Condition func(*Node) bool

// Hovered returns a Condition that is true while the pointer is inside the
// node or one of its descendants (its hover chain). Usable in StyleWhen.
func Hovered() Condition {
	return func(n *Node) bool {
		if n == nil {
			return false
		}
		return n.hoverSignal().Get()
	}
}

// Pressed returns a Condition that is true while the node is pressed (mouse
// down tracked by built-in press or custom pointer capture). Usable in StyleWhen.
func Pressed() Condition {
	return func(n *Node) bool {
		if n == nil {
			return false
		}
		return n.pressSignal().Get()
	}
}

// Focused returns a Condition that is true while the node has keyboard focus.
// Usable in StyleWhen.
func Focused() Condition {
	return func(n *Node) bool {
		if n == nil {
			return false
		}
		return n.FocusedSig().Get()
	}
}

func readBoolValue[V BoolValue](n *Node, v V) func() bool {
	if c, ok := any(v).(Condition); ok {
		return func() bool { return c(n) }
	}
	switch x := any(v).(type) {
	case bool:
		return func() bool { return x }
	case func() bool:
		return x
	case *Signal[bool]:
		return x.Get
	case *Memo[bool]:
		return x.Get
	}
	return func() bool { return false }
}

// BaseStyle applies component base attributes at the point it is called. Declare
// BaseStyle before user .Style(...) (or chain helpers); later declarations win
// through normal styleOwners ordering, including over reactive BaseStyle attrs.
func (n *Node) BaseStyle(attrs ...Attr) *Node {
	if n == nil {
		return n
	}
	n.applyAttrs(attrs...)
	return n
}

// Vertical sets the container or SliderBase direction to Vertical (default
// when called without arguments, Horizontal when passed false).
func (n *Node) Vertical(on ...bool) *Node {
	if n == nil {
		return n
	}
	v := true
	if len(on) > 0 {
		v = on[0]
	}
	if v {
		n.dir = Vertical
	} else {
		n.dir = Horizontal
	}
	n.styleChanged()
	return n
}

// Horizontal sets the container or SliderBase direction to Horizontal (or
// Vertical when passed false).
func (n *Node) Horizontal(on ...bool) *Node {
	return n.Vertical(!(len(on) == 0 || on[0]))
}

// styleWhenLayer evaluates conditional attributes once into a private shadow
// node and participates in pure declaration-order style resolution. Every prop
// owned by a layer has a fixed token allocated at declaration position on the
// host node's styleSeq, so numeric token order IS declaration order on the chain.
type styleWhenLayer struct {
	host   *Node
	shadow *Node
	owner  *owner

	props  []styleProp
	tokens map[styleProp]uint32
	open   bool
}

// StyleWhen applies attrs as a conditional style layer on the node whenever cond
// evaluates to true, restoring lower-layer values when cond becomes false.
// Style priority is purely declaration order on the chain (like Style(a, b)):
// later StyleWhen layers and later user .Style declarations win over earlier
// ones whenever active, independent of signal toggle order. Layout-affecting
// props mark layout dirty; paint-only props only mark paint dirty.
func StyleWhen[V BoolValue](cond V, attrs ...Attr) Attr {
	copied := append([]Attr(nil), attrs...)
	return Attr{apply: func(n *Node) {
		if n == nil || len(copied) == 0 {
			return
		}
		inter := n.ensureInter()
		if _, ok := any(cond).(Condition); ok {
			inter.hoverWatch = true
		}
		// On the first conditional layer on this node, snapshot the pure outer
		// (non-conditional) style state and plain owner tokens.
		if len(inter.styleLayers) == 0 {
			inter.baseSt = n.st
			inter.baseBg, inter.baseFg, inter.baseBorder = n.background, n.foreground, n.borderColor
			inter.baseOwners = make(map[styleProp]uint32, len(n.styleOwners))
			for p, t := range n.styleOwners {
				inter.baseOwners[p] = t
			}
		}

		l := &styleWhenLayer{host: n, tokens: make(map[styleProp]uint32)}
		parentOwner := n.owner
		if parentOwner == nil {
			parentOwner = currentOwner
		}
		l.owner = newOwner(parentOwner)

		sh := &Node{st: n.st, theme: n.resolvedTheme(), styleOwners: make(map[styleProp]uint32)}
		sh.inter = &nodeInteraction{
			onShadowStyle: func() { l.resolveAndInvalidate() },
			onShadowPaint: func() { l.resolveAndInvalidate() },
		}
		l.shadow = sh

		func() {
			prevOwner := currentOwner
			currentOwner = l.owner
			defer func() { currentOwner = prevOwner }()
			l.shadow.applyAttrs(copied...)
			for p := range sh.styleOwners {
				l.tokens[p] = 0
			}
			l.props = l.props[:0]
			for p := range l.tokens {
				l.props = append(l.props, p)
			}
			sort.Slice(l.props, func(i, j int) bool { return l.props[i] < l.props[j] })
			for _, p := range l.props {
				n.styleSeq++
				l.tokens[p] = n.styleSeq
			}
			Bind(readBoolValue(n, cond), func(on bool) { l.setOpen(on) })
		}()

		inter.styleLayers = append(inter.styleLayers, l)
	}}
}

// setOpen toggles layer participation and resolves live properties from the
// current open layer stack plus outer base declarations.
func (l *styleWhenLayer) setOpen(on bool) {
	if on == l.open {
		return
	}
	l.open = on
	l.resolveAndInvalidate()
}

func (l *styleWhenLayer) resolveAndInvalidate() {
	if l == nil || l.host == nil {
		return
	}
	n := l.host
	layoutAffected := false
	applied := false
	for _, p := range l.props {
		// Only invalidate for layout if the live property actually changed (or
		// the prop affects layout and layer changed) - resolve reports whether
		// this prop's winner is live-updated below.
		if n.resolveStyleProp(p) && isLayoutStyleProp(p) {
			layoutAffected = true
		}
		applied = true
	}
	if !applied {
		return
	}
	if layoutAffected {
		n.styleChanged()
	} else {
		n.paintChanged()
	}
}

// resolveStyleProp computes the winning declaration for one style property:
// among the outer plain owner token (always active) and tokens of all currently
// open layers for that prop, the numerically largest token wins (since tokens are
// allocated in chain declaration order). It sets n.styleOwners and n.st for that
// prop and returns whether the value was written to live n.st.
func (n *Node) resolveStyleProp(p styleProp) bool {
	inter := n.inter
	if inter == nil {
		return false
	}
	baseTok, baseOK := inter.baseOwners[p]
	winnerTok := baseTok
	winnerLayer := (*styleWhenLayer)(nil)
	hasWinner := baseOK
	for _, l := range inter.styleLayers {
		if !l.open {
			continue
		}
		lt, ok := l.tokens[p]
		if !ok {
			continue
		}
		if !hasWinner || lt > winnerTok {
			winnerTok = lt
			winnerLayer = l
			hasWinner = true
		}
	}

	if winnerLayer != nil {
		if n.styleOwners == nil {
			n.styleOwners = make(map[styleProp]uint32)
		}
		n.styleOwners[p] = winnerTok
		copyStyleProp(&n.st, &winnerLayer.shadow.st, p)
		switch p {
		case stylePropBackground:
			n.background = winnerLayer.shadow.background
		case stylePropForeground:
			n.foreground = winnerLayer.shadow.foreground
		case stylePropBorderColor:
			n.borderColor = winnerLayer.shadow.borderColor
		}
		return true
	}

	// Outer plain style wins.
	if baseOK {
		if n.styleOwners == nil {
			n.styleOwners = make(map[styleProp]uint32)
		}
		n.styleOwners[p] = baseTok
	} else if n.styleOwners != nil {
		delete(n.styleOwners, p)
	}
	if len(inter.styleLayers) > 0 {
		copyStyleProp(&n.st, &inter.baseSt, p)
		switch p {
		case stylePropBackground:
			n.background = inter.baseBg
		case stylePropForeground:
			n.foreground = inter.baseFg
		case stylePropBorderColor:
			n.borderColor = inter.baseBorder
		}
	}
	return true
}

// notePlainStyleClaim records an outer non-layer token claim in baseOwners while
// conditional layers exist on the node so resolveStyleProp compares against the
// latest plain declaration token.
func (n *Node) notePlainStyleClaim(p styleProp, tok uint32) {
	if n.inter == nil || len(n.inter.styleLayers) == 0 || n.inter.baseOwners == nil {
		return
	}
	if prev, ok := n.inter.baseOwners[p]; !ok || tok > prev {
		n.inter.baseOwners[p] = tok
	}
}

// writeStyledProp applies a style attribute's write on the node (or shadow node).
// On plain nodes without StyleWhen layers it takes a direct fast path. When the
// node hosts StyleWhen layers, non-layer writes update the outer base buffer and
// then run the declaration-order resolver so masked outer reactive updates are
// never lost and open higher-priority layers stay visible. Returns true when the
// caller should mark layout/paint dirty.
func (n *Node) writeStyledProp(prop styleProp, token uint32, set func(*styleState)) bool {
	if n.inter == nil || len(n.inter.styleLayers) == 0 {
		if n.styleOwners[prop] == token {
			set(&n.st)
			return true
		}
		return false
	}
	// Write into the outer plain buffer.
	set(&n.inter.baseSt)
	n.notePlainStyleClaim(prop, token)
	n.resolveStyleProp(prop)
	// Also keep live n.styleOwners for plain bindings when no layer overrides:
	// outer callback value is applied via baseSt whenever base wins.
	return true
}

func copyStyleProp(dst, src *styleState, p styleProp) {
	switch p {
	case stylePropBackground:
		dst.Background = src.Background
	case stylePropForeground:
		dst.Foreground = src.Foreground
	case stylePropBorderColor:
		dst.BorderColor = src.BorderColor
	case stylePropBorderWidth:
		dst.BorderWidth = src.BorderWidth
	case stylePropFontSize:
		dst.FontSize = src.FontSize
	case stylePropFontWeight:
		dst.FontWeight = src.FontWeight
	case stylePropTextAlign:
		dst.TextAlign = src.TextAlign
	case stylePropAlign:
		dst.Align = src.Align
	case stylePropJustify:
		dst.Justify = src.Justify
	case stylePropMonospace:
		dst.Monospace = src.Monospace
	case stylePropDisabled, stylePropIndeterminate:
		// Controlled via dedicated Disabled/Indeterminate bindings, not copied here.
	case stylePropWidth:
		dst.Width = src.Width
	case stylePropHeight:
		dst.Height = src.Height
	case stylePropMinWidth:
		dst.MinWidth = src.MinWidth
	case stylePropMaxWidth:
		dst.MaxWidth = src.MaxWidth
	case stylePropMinHeight:
		dst.MinHeight = src.MinHeight
	case stylePropMaxHeight:
		dst.MaxHeight = src.MaxHeight
	case stylePropPaddingTop:
		dst.PaddingTop = src.PaddingTop
	case stylePropPaddingRight:
		dst.PaddingRight = src.PaddingRight
	case stylePropPaddingBottom:
		dst.PaddingBottom = src.PaddingBottom
	case stylePropPaddingLeft:
		dst.PaddingLeft = src.PaddingLeft
	case stylePropMarginTop:
		dst.MarginTop = src.MarginTop
	case stylePropMarginRight:
		dst.MarginRight = src.MarginRight
	case stylePropMarginBottom:
		dst.MarginBottom = src.MarginBottom
	case stylePropMarginLeft:
		dst.MarginLeft = src.MarginLeft
	case stylePropGap:
		dst.Gap = src.Gap
	case stylePropRadius:
		dst.Radius = src.Radius
	}
}

func isLayoutStyleProp(p styleProp) bool {
	switch p {
	case stylePropWidth, stylePropHeight,
		stylePropMinWidth, stylePropMaxWidth, stylePropMinHeight, stylePropMaxHeight,
		stylePropPaddingTop, stylePropPaddingRight, stylePropPaddingBottom, stylePropPaddingLeft,
		stylePropMarginTop, stylePropMarginRight, stylePropMarginBottom, stylePropMarginLeft,
		stylePropGap, stylePropFontSize, stylePropFontWeight, stylePropAlign, stylePropJustify, stylePropMonospace:
		return true
	default:
		return false
	}
}
