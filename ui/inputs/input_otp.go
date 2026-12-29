package inputs

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/amuluze/kite/ui"
)

// OTPMode selects the characters accepted by an InputOTP cell.
//
// OTPMode is part of the opt-in inputs component package and
// may change before it reaches the stable API baseline.
type OTPMode int

const (
	// OTPNumeric accepts digits 0-9 in each cell.
	// OTPNumeric is part of the opt-in inputs component package and
	// may change before it reaches the stable API baseline.
	OTPNumeric OTPMode = iota
	// OTPAlphanumeric accepts Unicode letters and digits in each cell.
	// OTPAlphanumeric is part of the opt-in inputs component
	// package and may change before it reaches the stable API baseline.
	OTPAlphanumeric
)

// InputOTPOptions configures an InputOTP.
//
// InputOTPOptions is part of the opt-in inputs component package
// and may change before it reaches the stable API baseline.
type InputOTPOptions struct {
	// Length is the number of single-character cells. Values <= 0 default to 6.
	Length int
	// Mode selects numeric-only or alphanumeric filtering. The zero value is
	// OTPNumeric.
	Mode OTPMode
	// Disabled disables every cell.
	Disabled bool
	// Label is the accessible name for the code group and cell labels.
	Label string
	// OnComplete runs when user input fills the final cell.
	OnComplete func(string)
}

// InputOTP returns a fixed-length one-time-code input bound to value. Each
// cell holds one filtered character; typing or pasting multiple characters
// distributes them across the following cells, and focus advances as cells are
// filled. Backspace on an empty cell clears and returns to the previous cell,
// while arrow keys and Home/End move between cells. External writes to value
// synchronize cells without moving focus.
//
// InputOTP composes public Kite controls for opt-in use and
// remains experimental until validated and promoted.
func InputOTP(value *ui.Signal[string], opts InputOTPOptions) *ui.Node {
	metrics := ui.DefaultTheme.Metrics
	if value == nil {
		value = ui.NewSignal("")
	}
	length := opts.Length
	if length <= 0 {
		length = 6
	}
	mode := opts.Mode
	sanitize := func(s string) string {
		var b strings.Builder
		for _, r := range s {
			switch mode {
			case OTPAlphanumeric:
				if unicode.IsLetter(r) || unicode.IsDigit(r) {
					b.WriteRune(r)
				}
			default:
				if r >= '0' && r <= '9' {
					b.WriteRune(r)
				}
			}
		}
		return b.String()
	}

	initRunes := []rune(sanitize(value.Peek()))
	if len(initRunes) > length {
		initRunes = initRunes[:length]
	}
	cells := make([]*ui.Signal[string], length)
	vals := make([]string, length)
	prev := make([]string, length)
	cellNodes := make([]*ui.Node, length)
	for i := 0; i < length; i++ {
		ch := ""
		if i < len(initRunes) {
			ch = string(initRunes[i])
		}
		cells[i] = ui.NewSignal(ch)
		vals[i] = ch
		prev[i] = ch
	}

	root := ui.Row().
		Gap(metrics.SpaceXS).
		Align(ui.AlignCenter).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(defaultLabel(opts.Label, "One-time code")).
		Disabled(opts.Disabled)

	cellLabel := opts.Label
	if cellLabel == "" {
		if mode == OTPAlphanumeric {
			cellLabel = "Character"
		} else {
			cellLabel = "Digit"
		}
	}
	cellSize := metrics.ControlHeight

	root.Children(func() {
		for i := 0; i < length; i++ {
			index := i
			cell := ui.TextFieldBase(cells[index]).
				Width(cellSize).
				Height(metrics.ControlHeight).
				MinHeight(metrics.ControlHeight).
				AccessibilityLabel(fmt.Sprintf("%s %d of %d", cellLabel, index+1, length))
			cell.Style(ui.Background(ui.ThemeField), ui.Border(1, ui.ThemeBorder), ui.Radius(metrics.RadiusControl))
			cell.Style(ui.StyleWhen(ui.Focused(), ui.BorderWidth(2), ui.BorderColor(ui.ThemeFocus)))
			cellNodes[index] = cell
		}
	})

	var lastComplete string
	syncValue := func(user bool) {
		joined := strings.Join(vals, "")
		value.Set(joined)
		if len(joined) < length {
			lastComplete = ""
			return
		}
		if user && joined != lastComplete {
			lastComplete = joined
			if opts.OnComplete != nil {
				opts.OnComplete(joined)
			}
		}
	}
	clearCell := func(idx int) {
		if idx < 0 || idx >= length {
			return
		}
		vals[idx] = ""
		prev[idx] = ""
		cells[idx].Set("")
	}

	for i := 0; i < length; i++ {
		index := i
		ui.NewEffect(func() {
			raw := cells[index].Get()
			if raw == prev[index] {
				return
			}
			prev[index] = raw
			chars := []rune(sanitize(raw))
			if len(chars) == 0 {
				vals[index] = ""
				prev[index] = ""
				if raw != "" {
					cells[index].Set("")
				}
				syncValue(true)
				return
			}
			if len(chars) == 1 {
				ch := string(chars[0])
				vals[index] = ch
				prev[index] = ch
				if raw != ch {
					cells[index].Set(ch)
				}
				syncValue(true)
				if index+1 < length {
					cellNodes[index+1].RequestFocus()
				}
				return
			}
			if len(chars) > length-index {
				chars = chars[:length-index]
			}
			last := index
			for k, r := range chars {
				idx := index + k
				ch := string(r)
				old := vals[idx]
				vals[idx] = ch
				prev[idx] = ch
				if old != ch {
					cells[idx].Set(ch)
				}
				last = idx
			}
			syncValue(true)
			next := last + 1
			if next >= length {
				next = last
			}
			cellNodes[next].RequestFocus()
		})

		cellNodes[index].OnKey(func(ev ui.KeyEvent) bool {
			switch ev.Key {
			case "Backspace":
				if vals[index] != "" {
					clearCell(index)
					syncValue(true)
					if index > 0 {
						cellNodes[index-1].RequestFocus()
					}
					return true
				}
				if index > 0 {
					clearCell(index - 1)
					syncValue(true)
					cellNodes[index-1].RequestFocus()
				}
				return true
			case "Delete":
				if vals[index] != "" {
					clearCell(index)
					syncValue(true)
				}
				return true
			case "Left", "ArrowLeft":
				if index > 0 {
					cellNodes[index-1].RequestFocus()
				}
				return true
			case "Right", "ArrowRight":
				if index+1 < length {
					cellNodes[index+1].RequestFocus()
				}
				return true
			case "Home":
				cellNodes[0].RequestFocus()
				return true
			case "End":
				cellNodes[length-1].RequestFocus()
				return true
			}
			return false
		})
	}

	// External value writes populate or clear cells without moving focus.
	ui.NewEffect(func() {
		v := value.Get()
		chars := []rune(sanitize(v))
		if len(chars) > length {
			chars = chars[:length]
		}
		for i := 0; i < length; i++ {
			ch := ""
			if i < len(chars) {
				ch = string(chars[i])
			}
			if vals[i] != ch {
				vals[i] = ch
				prev[i] = ch
				cells[i].Set(ch)
			} else {
				prev[i] = ch
			}
		}
		if len(chars) < length {
			lastComplete = ""
		}
	})
	return root
}

func defaultLabel(v, fallback string) string {
	if v != "" {
		return v
	}
	return fallback
}
