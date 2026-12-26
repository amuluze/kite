package ui

import "fmt"

// Dim is a width or height specification.
type Dim struct {
	Mode  DimMode
	Value float64
}

// DimMode says how a dimension is resolved.
type DimMode uint8

const (
	// Auto sizes to the widget's natural content.
	DimAuto DimMode = iota
	// Fixed uses the dimension's value in points.
	DimFixed
	// Fill expands to the parent's available space; in a linear container's
	// main axis it shares leftover space with siblings.
	DimFill
	// DimPercent resolves to Value percent of the parent's content-box size on
	// a definite axis. On an unbounded main axis it degrades to natural size.
	DimPercent
)

// Px returns a fixed dimension.
func Px(v float64) Dim { return Dim{Mode: DimFixed, Value: v} }

// FillDim is the fill dimension.
var FillDim = Dim{Mode: DimFill}

// Percent returns a dimension that resolves to p percent of the parent's
// content-box size on that axis (Percent(50) is 50%). Negative or NaN input
// clamps to 0. In a Scroll container's unbounded main axis it degrades to
// natural content size.
func Percent(p float64) Dim {
	if p != p || p < 0 {
		p = 0
	}
	return Dim{Mode: DimPercent, Value: p}
}

// Align is a cross-axis alignment.
type AlignMode uint8

const (
	AlignStart AlignMode = iota
	AlignCenter
	AlignEnd
	AlignStretch
)

// Justify is a main-axis alignment.
type JustifyMode uint8

const (
	JustifyStart JustifyMode = iota
	JustifyCenter
	JustifyEnd
	JustifySpaceBetween
	JustifyAround
	JustifyEvenly
)

// FontWeight selects a system font weight.
type FontWeight uint8

const (
	WeightRegular FontWeight = iota
	WeightMedium
	WeightSemibold
	WeightBold
)

// TextStyle selects horizontal text alignment inside a text box.
type TextAlign uint8

const (
	TextStart TextAlign = iota
	TextCenter
	TextEnd
)

// Attr is one declarative style property. Attrs may carry signals, memos or
// functions; the element binds to them.
type Attr struct {
	apply func(n *Node)
}

// styleProp identifies a style property whose reactive writes are ordered by
// attribute application.
type styleProp uint8

const (
	stylePropBackground styleProp = iota
	stylePropForeground
	stylePropBorderColor
	stylePropFontSize
	stylePropDisabled
	stylePropWidth
	stylePropHeight
	stylePropIndeterminate
	stylePropMinWidth
	stylePropMaxWidth
	stylePropMinHeight
	stylePropMaxHeight
	stylePropPaddingTop
	stylePropPaddingRight
	stylePropPaddingBottom
	stylePropPaddingLeft
	stylePropMarginTop
	stylePropMarginRight
	stylePropMarginBottom
	stylePropMarginLeft
	stylePropGap
	stylePropRadius
	stylePropBorderWidth
	stylePropFontWeight
	stylePropTextAlign
	stylePropAlign
	stylePropJustify
	stylePropMonospace
)

// LengthValue is what Width and Height accept: a Dim, a point number (int or
// float64), the string "fill", or a function, Signal or Memo producing a Dim,
// float64 or int. The string form only accepts "fill"; other strings panic.
type LengthValue interface {
	Dim | int | float64 | string |
		func() Dim | func() float64 | func() int |
		*Signal[Dim] | *Signal[float64] | *Signal[int] |
		*Memo[Dim] | *Memo[float64] | *Memo[int]
}

// Disabled sets whether the node and its descendants accept input. Accepts a
// bool, signal, memo or function.
func Disabled[V BoolValue](v V) Attr {
	return Attr{apply: func(n *Node) {
		layer := n.bindStyleProp(stylePropDisabled)
		Bind(readBoolValue(n, v), func(b bool) {
			if !n.ownsStyleProp(stylePropDisabled, layer) {
				return
			}
			n.setDisabled(b)
		})
	}}
}

// Indeterminate sets Checkbox mixed-state visually from a bool, Signal, Memo,
// or function. The value binding writes n.indeterminate without changing the
// bound checked signal.
func Indeterminate[V BoolValue](v V) Attr {
	return Attr{apply: func(n *Node) {
		if n.kind != kindCheckbox {
			return
		}
		layer := n.bindStyleProp(stylePropIndeterminate)
		bindBool(v, func(b bool) {
			if !n.ownsStyleProp(stylePropIndeterminate, layer) {
				return
			}
			if n.indeterminate != b {
				n.indeterminate = b
				n.paintChanged()
			}
		})
	}}
}

// Style combines attrs into a reusable value; later attrs override earlier
// ones.
func Style(attrs ...Attr) []Attr { return attrs }

func (n *Node) applyAttrs(attrs ...Attr) {
	for _, a := range attrs {
		if a.apply != nil {
			a.apply(n)
		}
	}
}

// claimStyleProp marks p as written by a plain attribute. Once a node has
// reactive style properties, later plain writes take ownership and silence
// earlier bindings for that property.
func (n *Node) claimStyleProp(p styleProp) uint32 {
	n.styleSeq++
	if n.styleOwners == nil {
		n.styleOwners = make(map[styleProp]uint32)
	}
	n.styleOwners[p] = n.styleSeq
	n.notePlainStyleClaim(p, n.styleSeq)
	return n.styleSeq
}

// bindStyleProp marks p as owned by a reactive attribute before the binding's
// initial run.
func (n *Node) bindStyleProp(p styleProp) uint32 {
	n.styleSeq++
	if n.styleOwners == nil {
		n.styleOwners = make(map[styleProp]uint32)
	}
	n.styleOwners[p] = n.styleSeq
	n.notePlainStyleClaim(p, n.styleSeq)
	return n.styleSeq
}

func (n *Node) ownsStyleProp(p styleProp, layer uint32) bool {
	return n.styleOwners[p] == layer
}

func (n *Node) hasStyleProp(p styleProp) bool {
	_, ok := n.styleOwners[p]
	return ok
}

// Style applies attrs to the element and returns it for chaining.
func (n *Node) Style(attrs ...Attr) *Node {
	n.applyAttrs(attrs...)
	return n
}

// styleState holds an element's resolved style.
type styleState struct {
	Width  Dim
	Height Dim

	MinWidth, MaxWidth, MinHeight, MaxHeight Dim
	Basis                                    Dim
	GrowWeight, ShrinkWeight                 float64
	growSet, shrinkSet                       bool
	AlignSelf                                AlignMode
	alignSelfSet                             bool
	flowWrap                                 bool

	MarginTop, MarginRight, MarginBottom, MarginLeft     float64
	PaddingTop, PaddingRight, PaddingBottom, PaddingLeft float64
	Gap                                                  float64

	Align   AlignMode
	Justify JustifyMode

	Background  Color
	Foreground  Color
	BorderColor Color
	BorderWidth float64
	Radius      float64

	FontSize   float64
	FontWeight FontWeight
	TextAlign  TextAlign
	Monospace  bool
}

func defaultStyleFor(th *Theme) styleState {
	foreground := Color{}
	fontSize := 14.0
	if th != nil {
		foreground = th.Text
		if th.Metrics.FontSizeBody > 0 {
			fontSize = th.Metrics.FontSizeBody
		}
	}
	return styleState{
		Foreground: foreground,
		Background: ColorClear,
		FontSize:   fontSize,
	}
}

// --- style attributes ---

// Width sets the element width. Accepts Dim, int, float64, the string "fill",
// or a function, Signal or Memo producing Dim, float64 or int. Unsupported
// values and strings other than "fill" panic at declaration time.
func Width[V LengthValue](v V) Attr {
	return lengthAttr(stylePropWidth, "Width", v)
}

// Height sets the element height; accepted values match Width.
func Height[V LengthValue](v V) Attr {
	return lengthAttr(stylePropHeight, "Height", v)
}

func writeDimField(st *styleState, prop styleProp, d Dim) {
	switch prop {
	case stylePropWidth:
		st.Width = d
	case stylePropHeight:
		st.Height = d
	case stylePropMinWidth:
		st.MinWidth = d
	case stylePropMaxWidth:
		st.MaxWidth = d
	case stylePropMinHeight:
		st.MinHeight = d
	case stylePropMaxHeight:
		st.MaxHeight = d
	}
}

func lengthAttr(prop styleProp, name string, v any) Attr {
	isConstraint := prop == stylePropMinWidth || prop == stylePropMaxWidth || prop == stylePropMinHeight || prop == stylePropMaxHeight
	if isStaticLength(v) {
		d := staticDim(v, name)
		return Attr{apply: func(n *Node) {
			if isConstraint && d.Mode == DimFill {
				panic(fmt.Sprintf("ui: %s: \"fill\" is not a constraint (use Px, Percent, or Dim{} to clear)", name))
			}
			layer := n.bindStyleProp(prop)
			if n.writeStyledProp(prop, layer, func(st *styleState) { writeDimField(st, prop, d) }) {
				n.styleChanged()
			}
		}}
	}
	var bindFn func(func(Dim))
	switch x := v.(type) {
	case func() Dim:
		bindFn = func(set func(Dim)) { Bind(x, set) }
	case func() float64:
		bindFn = func(set func(Dim)) { Bind(func() Dim { return Px(x()) }, set) }
	case func() int:
		bindFn = func(set func(Dim)) { Bind(func() Dim { return Px(float64(x())) }, set) }
	case *Signal[Dim]:
		bindFn = func(set func(Dim)) { Bind(x.Get, set) }
	case *Signal[float64]:
		bindFn = func(set func(Dim)) { Bind(func() Dim { return Px(x.Get()) }, set) }
	case *Signal[int]:
		bindFn = func(set func(Dim)) { Bind(func() Dim { return Px(float64(x.Get())) }, set) }
	case *Memo[Dim]:
		bindFn = func(set func(Dim)) { Bind(x.Get, set) }
	case *Memo[float64]:
		bindFn = func(set func(Dim)) { Bind(func() Dim { return Px(x.Get()) }, set) }
	case *Memo[int]:
		bindFn = func(set func(Dim)) { Bind(func() Dim { return Px(float64(x.Get())) }, set) }
	default:
		panic(fmt.Sprintf("ui: %s: unsupported value type %T (want Dim, int, float64, \"fill\", or reactive source)", name, v))
	}
	return Attr{apply: func(n *Node) {
		layer := n.bindStyleProp(prop)
		bindFn(func(d Dim) {
			if isConstraint && d.Mode == DimFill {
				panic(fmt.Sprintf("ui: %s: \"fill\" is not a constraint (use Px, Percent, or Dim{} to clear)", name))
			}
			if n.writeStyledProp(prop, layer, func(st *styleState) { writeDimField(st, prop, d) }) {
				n.styleChanged()
			}
		})
	}}
}

// MinWidth sets the minimum border-box width (points, Dim, Percent or reactive).
// Dim{} clears it back to the widget's automatic minimum. "fill" panics.
func MinWidth[V LengthValue](v V) Attr { return lengthAttr(stylePropMinWidth, "MinWidth", v) }

// MaxWidth sets the maximum border-box width (Dim{}, Px or Percent). If smaller
// than MinWidth, MinWidth wins. "fill" panics.
func MaxWidth[V LengthValue](v V) Attr { return lengthAttr(stylePropMaxWidth, "MaxWidth", v) }

// MinHeight sets the minimum border-box height; accepted values match MinWidth.
func MinHeight[V LengthValue](v V) Attr { return lengthAttr(stylePropMinHeight, "MinHeight", v) }

// MaxHeight sets the maximum border-box height; accepted values match MaxWidth.
func MaxHeight[V LengthValue](v V) Attr { return lengthAttr(stylePropMaxHeight, "MaxHeight", v) }

func isStaticLength(v any) bool {
	switch v.(type) {
	case Dim, float64, int, string:
		return true
	}
	return false
}

func staticDim(v any, name string) Dim {
	switch x := v.(type) {
	case Dim:
		return x
	case float64:
		return Px(x)
	case int:
		return Px(float64(x))
	case string:
		if x == "fill" {
			return FillDim
		}
		panic(fmt.Sprintf("ui: %s string value %q must be \"fill\" (use Px for points)", name, x))
	default:
		panic(fmt.Sprintf("ui: %s: unsupported value type %T", name, v))
	}
}

// Fill sets both width and height to fill the parent.
func Fill() Attr {
	return Attr{apply: func(n *Node) {
		n.claimStyleProp(stylePropWidth)
		n.claimStyleProp(stylePropHeight)
		n.st.Width = FillDim
		n.st.Height = FillDim
		n.styleChanged()
	}}
}

// FillWidth sets width to fill the parent.
func FillWidth() Attr {
	return Attr{apply: func(n *Node) {
		n.claimStyleProp(stylePropWidth)
		n.st.Width = FillDim
		n.styleChanged()
	}}
}

// FillHeight sets height to fill the parent.
func FillHeight() Attr {
	return Attr{apply: func(n *Node) {
		n.claimStyleProp(stylePropHeight)
		n.st.Height = FillDim
		n.styleChanged()
	}}
}

func edgeNumberApply[V NumberValue](prop styleProp, v V, set func(s *styleState, x float64)) func(*Node) {
	return func(n *Node) {
		layer := n.bindStyleProp(prop)
		bindNumber(v, func(x float64) {
			if n.writeStyledProp(prop, layer, func(st *styleState) { set(st, x) }) {
				n.styleChanged()
			}
		})
	}
}

// Padding sets all four paddings; accepts NumberValue (number, function,
// Signal or Memo). Reactive bindings respect later per-edge declarations.
func Padding[V NumberValue](v V) Attr {
	return Attr{apply: func(n *Node) {
		props := [4]styleProp{stylePropPaddingTop, stylePropPaddingRight, stylePropPaddingBottom, stylePropPaddingLeft}
		var layers [4]uint32
		for i, p := range props {
			layers[i] = n.bindStyleProp(p)
		}
		bindNumber(v, func(x float64) {
			live := false
			live = n.writeStyledProp(props[0], layers[0], func(st *styleState) { st.PaddingTop = x }) || live
			live = n.writeStyledProp(props[1], layers[1], func(st *styleState) { st.PaddingRight = x }) || live
			live = n.writeStyledProp(props[2], layers[2], func(st *styleState) { st.PaddingBottom = x }) || live
			live = n.writeStyledProp(props[3], layers[3], func(st *styleState) { st.PaddingLeft = x }) || live
			if live {
				n.styleChanged()
			}
		})
	}}
}

// PaddingXY sets horizontal and vertical padding with NumberValue inputs.
func PaddingXY[X NumberValue, Y NumberValue](x X, y Y) Attr {
	return Attr{apply: func(n *Node) {
		edgeNumberApply[X](stylePropPaddingLeft, x, func(s *styleState, v float64) { s.PaddingLeft = v })(n)
		edgeNumberApply[X](stylePropPaddingRight, x, func(s *styleState, v float64) { s.PaddingRight = v })(n)
		edgeNumberApply[Y](stylePropPaddingTop, y, func(s *styleState, v float64) { s.PaddingTop = v })(n)
		edgeNumberApply[Y](stylePropPaddingBottom, y, func(s *styleState, v float64) { s.PaddingBottom = v })(n)
	}}
}

// PaddingLTRB sets left, top, right and bottom padding with NumberValue inputs.
func PaddingLTRB[L NumberValue, T NumberValue, R NumberValue, B NumberValue](l L, t T, r R, b B) Attr {
	return Attr{apply: func(n *Node) {
		edgeNumberApply[L](stylePropPaddingLeft, l, func(s *styleState, v float64) { s.PaddingLeft = v })(n)
		edgeNumberApply[T](stylePropPaddingTop, t, func(s *styleState, v float64) { s.PaddingTop = v })(n)
		edgeNumberApply[R](stylePropPaddingRight, r, func(s *styleState, v float64) { s.PaddingRight = v })(n)
		edgeNumberApply[B](stylePropPaddingBottom, b, func(s *styleState, v float64) { s.PaddingBottom = v })(n)
	}}
}

// Gap sets spacing between children; accepts NumberValue for reactive spacing.
func Gap[V NumberValue](v V) Attr {
	return Attr{apply: edgeNumberApply(stylePropGap, v, func(s *styleState, x float64) { s.Gap = x })}
}

// Margin sets all four outer margins; accepts NumberValue (reactive-capable).
func Margin[V NumberValue](v V) Attr {
	return Attr{apply: func(n *Node) {
		props := [4]styleProp{stylePropMarginTop, stylePropMarginRight, stylePropMarginBottom, stylePropMarginLeft}
		var layers [4]uint32
		for i, p := range props {
			layers[i] = n.bindStyleProp(p)
		}
		bindNumber(v, func(x float64) {
			live := false
			live = n.writeStyledProp(props[0], layers[0], func(st *styleState) { st.MarginTop = x }) || live
			live = n.writeStyledProp(props[1], layers[1], func(st *styleState) { st.MarginRight = x }) || live
			live = n.writeStyledProp(props[2], layers[2], func(st *styleState) { st.MarginBottom = x }) || live
			live = n.writeStyledProp(props[3], layers[3], func(st *styleState) { st.MarginLeft = x }) || live
			if live {
				n.styleChanged()
			}
		})
	}}
}

// MarginXY sets horizontal and vertical outer margins.
func MarginXY[X NumberValue, Y NumberValue](x X, y Y) Attr {
	return Attr{apply: func(n *Node) {
		edgeNumberApply[X](stylePropMarginLeft, x, func(s *styleState, v float64) { s.MarginLeft = v })(n)
		edgeNumberApply[X](stylePropMarginRight, x, func(s *styleState, v float64) { s.MarginRight = v })(n)
		edgeNumberApply[Y](stylePropMarginTop, y, func(s *styleState, v float64) { s.MarginTop = v })(n)
		edgeNumberApply[Y](stylePropMarginBottom, y, func(s *styleState, v float64) { s.MarginBottom = v })(n)
	}}
}

// MarginLTRB sets left, top, right and bottom outer margins.
func MarginLTRB[L NumberValue, T NumberValue, R NumberValue, B NumberValue](l L, t T, r R, b B) Attr {
	return Attr{apply: func(n *Node) {
		edgeNumberApply[L](stylePropMarginLeft, l, func(s *styleState, v float64) { s.MarginLeft = v })(n)
		edgeNumberApply[T](stylePropMarginTop, t, func(s *styleState, v float64) { s.MarginTop = v })(n)
		edgeNumberApply[R](stylePropMarginRight, r, func(s *styleState, v float64) { s.MarginRight = v })(n)
		edgeNumberApply[B](stylePropMarginBottom, b, func(s *styleState, v float64) { s.MarginBottom = v })(n)
	}}
}

// AlignSelf overrides the parent's cross-axis Align for this item.
func AlignSelf(a AlignMode) Attr {
	return Attr{apply: func(n *Node) {
		n.st.AlignSelf = a
		n.st.alignSelfSet = true
		n.styleChanged()
	}}
}

// Grow sets the flex-grow weight (default 1 when omitted). Non-positive weights
// disable growing for this item.
func Grow(weight ...float64) Attr {
	w := 1.0
	if len(weight) > 0 {
		w = weight[0]
	}
	if w != w || w < 0 {
		w = 0
	}
	return Attr{apply: func(n *Node) {
		n.st.GrowWeight = w
		n.st.growSet = true
		n.styleChanged()
	}}
}

// Shrink sets the flex-shrink weight (default 1 when omitted). Shrink(0) disables
// shrinking for this item.
func Shrink(weight ...float64) Attr {
	w := 1.0
	if len(weight) > 0 {
		w = weight[0]
	}
	if w != w || w < 0 {
		w = 0
	}
	return Attr{apply: func(n *Node) {
		n.st.ShrinkWeight = w
		n.st.shrinkSet = true
		n.styleChanged()
	}}
}

// NoShrink disables shrinking (default true when called without arguments).
// NoShrink(false) clears an explicit Shrink override back to the item default
// (0 for DimFixed sizes, 1 otherwise).
func NoShrink(on ...bool) Attr {
	v := true
	if len(on) > 0 {
		v = on[0]
	}
	return Attr{apply: func(n *Node) {
		if v {
			n.st.ShrinkWeight = 0
			n.st.shrinkSet = true
		} else {
			n.st.ShrinkWeight = 1
			n.st.shrinkSet = false
		}
		n.styleChanged()
	}}
}

// Basis sets the flex base size on the parent's main axis (Px, Percent, FillDim
// or Dim{} to clear back to automatic basis).
func Basis(v Dim) Attr {
	return Attr{apply: func(n *Node) {
		n.st.Basis = v
		n.styleChanged()
	}}
}

// Align sets cross-axis alignment of children.
func Align(a AlignMode) Attr {
	return Attr{apply: func(n *Node) {
		layer := n.bindStyleProp(stylePropAlign)
		if n.writeStyledProp(stylePropAlign, layer, func(st *styleState) { st.Align = a }) {
			n.styleChanged()
		}
	}}
}

// Justify sets main-axis alignment of children.
func Justify(j JustifyMode) Attr {
	return Attr{apply: func(n *Node) {
		layer := n.bindStyleProp(stylePropJustify)
		if n.writeStyledProp(stylePropJustify, layer, func(st *styleState) { st.Justify = j }) {
			n.styleChanged()
		}
	}}
}

func (n *Node) setBackgroundColor(c Color) {
	n.st.Background = c
	n.background = colorSetting{set: true}
	n.paintChanged()
}

func (n *Node) setBackgroundToken(t ThemeColor) {
	n.background = colorSetting{set: true, token: t, isToken: true}
	n.st.Background = n.resolvedTheme().color(t)
	n.paintChanged()
}

func (n *Node) setForegroundColor(c Color) {
	n.st.Foreground = c
	n.foreground = colorSetting{set: true}
	n.paintChanged()
}

func (n *Node) setForegroundToken(t ThemeColor) {
	n.foreground = colorSetting{set: true, token: t, isToken: true}
	n.st.Foreground = n.resolvedTheme().color(t)
	n.paintChanged()
}

func (n *Node) setBorderColorValue(c Color) {
	n.st.BorderColor = c
	n.borderColor = colorSetting{set: true}
	n.paintChanged()
}

func (n *Node) setBorderColorToken(t ThemeColor) {
	n.borderColor = colorSetting{set: true, token: t, isToken: true}
	n.st.BorderColor = n.resolvedTheme().color(t)
	n.paintChanged()
}

// Background sets the background color; accepts Color, ThemeColor, func,
// signal or memo.
func Background[V ColorValue](v V) Attr {
	if token, ok := any(v).(ThemeColor); ok {
		return Attr{apply: func(n *Node) {
			n.bindStyleProp(stylePropBackground)
			n.setBackgroundToken(token)
		}}
	}
	return Attr{apply: func(n *Node) {
		layer := n.bindStyleProp(stylePropBackground)
		bindColor(v, func(c Color) {
			if n.inter != nil && len(n.inter.styleLayers) > 0 {
				n.inter.baseBg = colorSetting{set: true}
			}
			if n.writeStyledProp(stylePropBackground, layer, func(st *styleState) { st.Background = c }) {
				n.background = colorSetting{set: true}
				n.paintChanged()
			}
		})
	}}
}

// Foreground sets the text and icon color.
func Foreground[V ColorValue](v V) Attr {
	if token, ok := any(v).(ThemeColor); ok {
		return Attr{apply: func(n *Node) {
			n.bindStyleProp(stylePropForeground)
			n.setForegroundToken(token)
		}}
	}
	return Attr{apply: func(n *Node) {
		layer := n.bindStyleProp(stylePropForeground)
		bindColor(v, func(c Color) {
			if n.inter != nil && len(n.inter.styleLayers) > 0 {
				n.inter.baseFg = colorSetting{set: true}
			}
			if n.writeStyledProp(stylePropForeground, layer, func(st *styleState) { st.Foreground = c }) {
				n.foreground = colorSetting{set: true}
				n.paintChanged()
			}
		})
	}}
}

// Border sets border width and color.
func Border[V ColorValue](width float64, color V) Attr {
	if token, ok := any(color).(ThemeColor); ok {
		return Attr{apply: func(n *Node) {
			wLayer := n.bindStyleProp(stylePropBorderWidth)
			n.writeStyledProp(stylePropBorderWidth, wLayer, func(st *styleState) { st.BorderWidth = width })
			n.bindStyleProp(stylePropBorderColor)
			n.setBorderColorToken(token)
		}}
	}
	return Attr{apply: func(n *Node) {
		wLayer := n.bindStyleProp(stylePropBorderWidth)
		n.writeStyledProp(stylePropBorderWidth, wLayer, func(st *styleState) { st.BorderWidth = width })
		layer := n.bindStyleProp(stylePropBorderColor)
		bindColor(color, func(c Color) {
			if n.inter != nil && len(n.inter.styleLayers) > 0 {
				n.inter.baseBorder = colorSetting{set: true}
			}
			if n.writeStyledProp(stylePropBorderColor, layer, func(st *styleState) { st.BorderColor = c }) {
				n.borderColor = colorSetting{set: true}
				n.paintChanged()
			}
		})
		if n.styleOwners[stylePropBorderWidth] == wLayer {
			n.paintChanged()
		}
	}}
}

// BorderColor sets the border color.
func BorderColor[V ColorValue](v V) Attr {
	if token, ok := any(v).(ThemeColor); ok {
		return Attr{apply: func(n *Node) {
			n.bindStyleProp(stylePropBorderColor)
			n.setBorderColorToken(token)
		}}
	}
	return Attr{apply: func(n *Node) {
		layer := n.bindStyleProp(stylePropBorderColor)
		bindColor(v, func(c Color) {
			if n.inter != nil && len(n.inter.styleLayers) > 0 {
				n.inter.baseBorder = colorSetting{set: true}
			}
			if n.writeStyledProp(stylePropBorderColor, layer, func(st *styleState) { st.BorderColor = c }) {
				n.borderColor = colorSetting{set: true}
				n.paintChanged()
			}
		})
	}}
}

// BorderWidth sets the border width in points.
func BorderWidth(w float64) Attr {
	return Attr{apply: func(n *Node) {
		layer := n.bindStyleProp(stylePropBorderWidth)
		if n.writeStyledProp(stylePropBorderWidth, layer, func(st *styleState) { st.BorderWidth = w }) {
			n.paintChanged()
		}
	}}
}

// Radius sets the corner radius and overrides Theme.Metrics default radii.
func Radius(v float64) Attr {
	return Attr{apply: func(n *Node) {
		layer := n.bindStyleProp(stylePropRadius)
		if n.writeStyledProp(stylePropRadius, layer, func(st *styleState) { st.Radius = v }) {
			n.paintChanged()
		}
	}}
}

// FontSize sets the text size in points.
func FontSize[V NumberValue](v V) Attr {
	return Attr{apply: func(n *Node) {
		layer := n.bindStyleProp(stylePropFontSize)
		bindNumber(v, func(x float64) {
			if n.writeStyledProp(stylePropFontSize, layer, func(st *styleState) { st.FontSize = x }) {
				n.styleChanged()
			}
		})
	}}
}

// FontWeight sets the text weight.
func FontWeightOf(w FontWeight) Attr {
	return Attr{apply: func(n *Node) {
		layer := n.bindStyleProp(stylePropFontWeight)
		if n.writeStyledProp(stylePropFontWeight, layer, func(st *styleState) { st.FontWeight = w }) {
			n.styleChanged()
		}
	}}
}

// TextAlignment sets horizontal alignment of text inside its box.
func TextAlignment(a TextAlign) Attr {
	return Attr{apply: func(n *Node) {
		layer := n.bindStyleProp(stylePropTextAlign)
		if n.writeStyledProp(stylePropTextAlign, layer, func(st *styleState) { st.TextAlign = a }) {
			n.paintChanged()
		}
	}}
}

// --- chaining helpers mirroring Viva's ergonomic widget API ---

func (n *Node) Width(v any) *Node           { return n.Style(lengthAttr(stylePropWidth, "Width", v)) }
func (n *Node) Height(v any) *Node          { return n.Style(lengthAttr(stylePropHeight, "Height", v)) }
func (n *Node) MinWidth(v any) *Node        { return n.Style(lengthAttr(stylePropMinWidth, "MinWidth", v)) }
func (n *Node) MaxWidth(v any) *Node        { return n.Style(lengthAttr(stylePropMaxWidth, "MaxWidth", v)) }
func (n *Node) MinHeight(v any) *Node       { return n.Style(lengthAttr(stylePropMinHeight, "MinHeight", v)) }
func (n *Node) MaxHeight(v any) *Node       { return n.Style(lengthAttr(stylePropMaxHeight, "MaxHeight", v)) }
func (n *Node) Fill() *Node                 { return n.Style(Fill()) }
func (n *Node) FillWidth() *Node            { return n.Style(FillWidth()) }
func (n *Node) FillHeight() *Node           { return n.Style(FillHeight()) }
func (n *Node) Pad(v float64) *Node         { return n.Style(Padding(v)) }
func (n *Node) PadXY(x, y float64) *Node    { return n.Style(PaddingXY(x, y)) }
func (n *Node) Gap(v float64) *Node         { return n.Style(Gap(v)) }
func (n *Node) Margin(v float64) *Node      { return n.Style(Margin(v)) }
func (n *Node) MarginXY(x, y float64) *Node { return n.Style(MarginXY(x, y)) }
func (n *Node) MarginLTRB(l, t, r, b float64) *Node {
	return n.Style(MarginLTRB(l, t, r, b))
}
func (n *Node) Align(a AlignMode) *Node      { return n.Style(Align(a)) }
func (n *Node) AlignSelf(a AlignMode) *Node  { return n.Style(AlignSelf(a)) }
func (n *Node) Justify(j JustifyMode) *Node  { return n.Style(Justify(j)) }
func (n *Node) Grow(weight ...float64) *Node { return n.Style(Grow(weight...)) }
func (n *Node) Shrink(weight ...float64) *Node {
	return n.Style(Shrink(weight...))
}
func (n *Node) NoShrink(on ...bool) *Node { return n.Style(NoShrink(on...)) }
func (n *Node) Basis(v Dim) *Node         { return n.Style(Basis(v)) }

// Experimental: not covered by the 1.0 frozen API contract.
//
// Monospace enables (default true) or disables monospaced text rendering for
// this node's own text content. Like FontSize and FontWeight, it does not
// inherit to descendants.
func (n *Node) Monospace(on ...bool) *Node {
	if n == nil {
		return n
	}
	v := true
	if len(on) > 0 {
		v = on[0]
	}
	if n.st.Monospace == v {
		return n
	}
	n.st.Monospace = v
	n.styleChanged()
	return n
}

// Flow enables (default true) or disables horizontal wrapping on a box container
// and switches the box to Horizontal direction when enabled.
func (n *Node) Flow(on ...bool) *Node {
	v := true
	if len(on) > 0 {
		v = on[0]
	}
	if v && n.kind == kindBox {
		n.dir = Horizontal
	}
	n.st.flowWrap = v
	n.styleChanged()
	return n
}
func (n *Node) Center() *Node {
	return n.Style(Align(AlignCenter), Justify(JustifyCenter))
}
func (n *Node) Radius(v float64) *Node { return n.Style(Radius(v)) }
func (n *Node) Border(w float64, v any) *Node {
	return n.Style(borderAttr(w, v))
}

func borderAttr(width float64, v any) Attr {
	var color Color
	var token ThemeColor
	hasToken := false
	reactive := false
	var fn func() Color
	switch x := v.(type) {
	case Color:
		color = x
	case ThemeColor:
		token = x
		hasToken = true
	case func() Color:
		fn = x
		reactive = true
	case *Signal[Color]:
		fn = x.Get
		reactive = true
	case *Memo[Color]:
		fn = x.Get
		reactive = true
	default:
		panic(fmt.Sprintf("ui: Border: unsupported color value type %T", v))
	}
	return Attr{apply: func(n *Node) {
		n.st.BorderWidth = width
		if hasToken {
			n.claimStyleProp(stylePropBorderColor)
			n.setBorderColorToken(token)
		} else if reactive {
			layer := n.bindStyleProp(stylePropBorderColor)
			Bind(fn, func(c Color) {
				if !n.ownsStyleProp(stylePropBorderColor, layer) {
					return
				}
				n.setBorderColorValue(c)
			})
		} else {
			n.claimStyleProp(stylePropBorderColor)
			n.setBorderColorValue(color)
		}
		n.paintChanged()
	}}
}

func (n *Node) Background(v any) *Node { return n.Style(colorAttr(v, true)) }
func (n *Node) Foreground(v any) *Node { return n.Style(colorAttr(v, false)) }
func (n *Node) FontSize(v any) *Node {
	switch x := v.(type) {
	case int:
		return n.Style(FontSize(x))
	case float64:
		return n.Style(FontSize(x))
	case func() float64:
		return n.Style(FontSize(x))
	case func() int:
		return n.Style(FontSize(x))
	case *Signal[float64]:
		return n.Style(FontSize(x))
	case *Signal[int]:
		return n.Style(FontSize(x))
	case *Memo[float64]:
		return n.Style(FontSize(x))
	case *Memo[int]:
		return n.Style(FontSize(x))
	default:
		panic(fmt.Sprintf("ui: FontSize: unsupported value type %T", v))
	}
}
func (n *Node) Bold() *Node                 { return n.Style(FontWeightOf(WeightBold)) }
func (n *Node) TextAlign(a TextAlign) *Node { return n.Style(TextAlignment(a)) }

// colorAttr resolves a dynamically typed color value for ergonomic methods.
func colorAttr(v any, background bool) Attr {
	prop := stylePropForeground
	name := "Foreground"
	if background {
		prop = stylePropBackground
		name = "Background"
	}
	set := func(n *Node, c Color) {
		if background {
			n.setBackgroundColor(c)
		} else {
			n.setForegroundColor(c)
		}
	}
	switch x := v.(type) {
	case Color:
		return Attr{apply: func(n *Node) {
			n.claimStyleProp(prop)
			set(n, x)
		}}
	case ThemeColor:
		return Attr{apply: func(n *Node) {
			n.claimStyleProp(prop)
			if background {
				n.setBackgroundToken(x)
			} else {
				n.setForegroundToken(x)
			}
		}}
	case func() Color:
		return Attr{apply: func(n *Node) {
			layer := n.bindStyleProp(prop)
			Bind(x, func(c Color) {
				if n.ownsStyleProp(prop, layer) {
					set(n, c)
				}
			})
		}}
	case *Signal[Color]:
		return Attr{apply: func(n *Node) {
			layer := n.bindStyleProp(prop)
			Bind(x.Get, func(c Color) {
				if n.ownsStyleProp(prop, layer) {
					set(n, c)
				}
			})
		}}
	case *Memo[Color]:
		return Attr{apply: func(n *Node) {
			layer := n.bindStyleProp(prop)
			Bind(x.Get, func(c Color) {
				if n.ownsStyleProp(prop, layer) {
					set(n, c)
				}
			})
		}}
	default:
		panic(fmt.Sprintf("ui: %s: unsupported color value type %T", name, v))
	}
}
