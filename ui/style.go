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
)

// Px returns a fixed dimension.
func Px(v float64) Dim { return Dim{Mode: DimFixed, Value: v} }

// FillDim is the fill dimension.
var FillDim = Dim{Mode: DimFill}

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
		bindBool(v, func(b bool) {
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
	if n.styleOwners != nil {
		n.styleOwners[p] = n.styleSeq
	}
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
	return n.styleSeq
}

func (n *Node) ownsStyleProp(p styleProp, layer uint32) bool {
	return n.styleOwners[p] == layer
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
}

func defaultStyleFor(th *Theme) styleState {
	foreground := Color{}
	if th != nil {
		foreground = th.Text
	}
	return styleState{
		Foreground: foreground,
		Background: ColorClear,
		FontSize:   14,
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

func lengthAttr(prop styleProp, name string, v any) Attr {
	setDim := func(n *Node, d Dim) {
		if prop == stylePropWidth {
			n.st.Width = d
		} else {
			n.st.Height = d
		}
		n.styleChanged()
	}
	if isStaticLength(v) {
		d := staticDim(v, name)
		return Attr{apply: func(n *Node) {
			n.claimStyleProp(prop)
			setDim(n, d)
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
			if n.ownsStyleProp(prop, layer) {
				setDim(n, d)
			}
		})
	}}
}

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

// Padding sets padding on all sides, in points.
func Padding(v float64) Attr {
	return Attr{apply: func(n *Node) {
		n.st.PaddingTop, n.st.PaddingRight, n.st.PaddingBottom, n.st.PaddingLeft = v, v, v, v
		n.styleChanged()
	}}
}

// PaddingXY sets horizontal and vertical padding.
func PaddingXY(x, y float64) Attr {
	return Attr{apply: func(n *Node) {
		n.st.PaddingLeft, n.st.PaddingRight = x, x
		n.st.PaddingTop, n.st.PaddingBottom = y, y
		n.styleChanged()
	}}
}

// PaddingLTRB sets padding on each side.
func PaddingLTRB(l, t, r, b float64) Attr {
	return Attr{apply: func(n *Node) {
		n.st.PaddingLeft, n.st.PaddingTop, n.st.PaddingRight, n.st.PaddingBottom = l, t, r, b
		n.styleChanged()
	}}
}

// Gap sets spacing between linear children.
func Gap(v float64) Attr {
	return Attr{apply: func(n *Node) {
		n.st.Gap = v
		n.styleChanged()
	}}
}

// Align sets cross-axis alignment of children.
func Align(a AlignMode) Attr {
	return Attr{apply: func(n *Node) {
		n.st.Align = a
		n.styleChanged()
	}}
}

// Justify sets main-axis alignment of children.
func Justify(j JustifyMode) Attr {
	return Attr{apply: func(n *Node) {
		n.st.Justify = j
		n.styleChanged()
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
			if !n.ownsStyleProp(stylePropBackground, layer) {
				return
			}
			n.setBackgroundColor(c)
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
			if !n.ownsStyleProp(stylePropForeground, layer) {
				return
			}
			n.setForegroundColor(c)
		})
	}}
}

// Border sets border width and color.
func Border[V ColorValue](width float64, color V) Attr {
	if token, ok := any(color).(ThemeColor); ok {
		return Attr{apply: func(n *Node) {
			n.st.BorderWidth = width
			n.bindStyleProp(stylePropBorderColor)
			n.setBorderColorToken(token)
		}}
	}
	return Attr{apply: func(n *Node) {
		n.st.BorderWidth = width
		layer := n.bindStyleProp(stylePropBorderColor)
		bindColor(color, func(c Color) {
			if !n.ownsStyleProp(stylePropBorderColor, layer) {
				return
			}
			n.setBorderColorValue(c)
		})
		n.paintChanged()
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
			if !n.ownsStyleProp(stylePropBorderColor, layer) {
				return
			}
			n.setBorderColorValue(c)
		})
	}}
}

// BorderWidth sets the border width.
func BorderWidth(w float64) Attr {
	return Attr{apply: func(n *Node) {
		n.st.BorderWidth = w
		n.paintChanged()
	}}
}

// Radius sets the corner radius.
func Radius(v float64) Attr {
	return Attr{apply: func(n *Node) {
		n.st.Radius = v
		n.paintChanged()
	}}
}

// FontSize sets the text size in points.
func FontSize[V NumberValue](v V) Attr {
	return Attr{apply: func(n *Node) {
		layer := n.bindStyleProp(stylePropFontSize)
		bindNumber(v, func(x float64) {
			if !n.ownsStyleProp(stylePropFontSize, layer) {
				return
			}
			n.st.FontSize = x
			n.styleChanged()
		})
	}}
}

// FontWeight sets the text weight.
func FontWeightOf(w FontWeight) Attr {
	return Attr{apply: func(n *Node) {
		n.st.FontWeight = w
		n.styleChanged()
	}}
}

// TextAlignment sets horizontal alignment of text inside its box.
func TextAlignment(a TextAlign) Attr {
	return Attr{apply: func(n *Node) {
		n.st.TextAlign = a
		n.paintChanged()
	}}
}

// --- chaining helpers mirroring Viva's ergonomic widget API ---

func (n *Node) Width(v any) *Node           { return n.Style(lengthAttr(stylePropWidth, "Width", v)) }
func (n *Node) Height(v any) *Node          { return n.Style(lengthAttr(stylePropHeight, "Height", v)) }
func (n *Node) Fill() *Node                 { return n.Style(Fill()) }
func (n *Node) FillWidth() *Node            { return n.Style(FillWidth()) }
func (n *Node) FillHeight() *Node           { return n.Style(FillHeight()) }
func (n *Node) Pad(v float64) *Node         { return n.Style(Padding(v)) }
func (n *Node) PadXY(x, y float64) *Node    { return n.Style(PaddingXY(x, y)) }
func (n *Node) Gap(v float64) *Node         { return n.Style(Gap(v)) }
func (n *Node) Align(a AlignMode) *Node     { return n.Style(Align(a)) }
func (n *Node) Justify(j JustifyMode) *Node { return n.Style(Justify(j)) }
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
