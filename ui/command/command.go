package command

import (
	"strconv"
	"strings"

	"github.com/amuluze/kite/ui"
)

const (
	defaultPlaceholder = "Type a command..."
	defaultEmptyText   = "No commands found"
	defaultInputLabel  = "Command input"
	defaultWidth       = 560.0
	defaultMaxListH    = 320.0
)

// Item describes one command in a Command palette.
type Item struct {
	// Label is the visible command title and primary filter text.
	Label string
	// Keywords are optional extra search terms matched case-insensitively
	// alongside Label.
	Keywords []string
	// Group is an optional section heading shown above grouped results.
	Group string
	// Shortcut is an optional keyboard shortcut hint displayed at the row end.
	Shortcut string
	// Disabled marks the item as unavailable: it stays visible but is skipped by
	// keyboard navigation and cannot be run.
	Disabled bool
	// OnRun runs when the command is activated via Enter, click, or AX press.
	OnRun func()
}

// Options configures a Command palette.
type Options struct {
	// Title is rendered in the Dialog header when non-empty.
	Title string
	// Placeholder is the input placeholder text (default "Type a command...").
	Placeholder string
	// EmptyText is shown when no items match the query (default "No commands found").
	EmptyText string
	// InputLabel is the input accessibility label (default "Command input").
	InputLabel string
	// Width is the Dialog card width in points (<= 0 defaults to 560).
	Width float64
	// Height optionally fixes the Dialog card height in points (<= 0 natural).
	Height float64
	// MaxListHeight caps the command list viewport height in points (<= 0
	// defaults to 320).
	MaxListHeight float64
	// DisableEscape keeps the palette open on Escape.
	DisableEscape bool
	// DisableOutsideClose keeps the palette open on scrim presses.
	DisableOutsideClose bool
	// OnClose runs at most once per opened instance, after open has been updated.
	OnClose func(ui.DialogCloseReason)
}

type commandEntry struct {
	item          Item
	lowerLabel    string
	lowerKeywords []string
}

type commandRow struct {
	header    bool
	group     string
	groupID   int
	itemIndex int
	disabled  bool
}

type commandRowKey struct {
	header bool
	id     int
}

// Command builds a modal command palette bound to open and scoped
// to the returned host node. It composes the core Dialog, TextInput, Scroll,
// Each and Show widgets publicly, so focus trapping/restoration, Escape and
// scrim close remain owned by the core Dialog. Enter, click, or AX press runs
// the selected item once and closes the palette; items are filtered
// case-insensitively by Label and Keywords, and empty input shows every item.
func Command(open *ui.Signal[bool], items []Item, opts Options) *ui.Node {
	host := ui.Column().Key("command-palette")
	if open == nil {
		return host
	}

	width := opts.Width
	if width <= 0 {
		width = defaultWidth
	}
	placeholder := opts.Placeholder
	if placeholder == "" {
		placeholder = defaultPlaceholder
	}
	emptyText := opts.EmptyText
	if emptyText == "" {
		emptyText = defaultEmptyText
	}
	inputLabel := opts.InputLabel
	if inputLabel == "" {
		inputLabel = defaultInputLabel
	}
	maxListH := opts.MaxListHeight
	if maxListH <= 0 {
		maxListH = defaultMaxListH
	}

	entries := make([]commandEntry, len(items))
	for i, it := range items {
		kw := make([]string, 0, len(it.Keywords))
		for _, k := range it.Keywords {
			kw = append(kw, strings.ToLower(k))
		}
		entries[i] = commandEntry{
			item:          it,
			lowerLabel:    strings.ToLower(it.Label),
			lowerKeywords: kw,
		}
	}

	dialogOpts := ui.DialogOptions{
		Title:           opts.Title,
		Width:           width,
		Height:          opts.Height,
		DisableEscape:   opts.DisableEscape,
		CloseOnScrim:    !opts.DisableOutsideClose,
		HideCloseButton: true,
		OnClose:         opts.OnClose,
	}

	host.Dialog(open, dialogOpts, func() {
		m := ui.DefaultTheme.Metrics
		rowH := m.RowHeight
		if rowH <= 0 {
			rowH = 30
		}

		query := ui.NewSignal("")
		rows := ui.NewMemoFunc(func() []commandRow {
			q := strings.ToLower(strings.TrimSpace(query.Get()))
			var order []string
			grouped := make(map[string][]int)
			for i := 0; i < len(entries); i++ {
				if !entryMatches(entries[i], q) {
					continue
				}
				g := entries[i].item.Group
				if _, ok := grouped[g]; !ok {
					order = append(order, g)
				}
				grouped[g] = append(grouped[g], i)
			}
			out := make([]commandRow, 0, len(entries)+len(order))
			for gi, g := range order {
				if g != "" {
					out = append(out, commandRow{header: true, group: g, groupID: gi})
				}
				for _, idx := range grouped[g] {
					out = append(out, commandRow{itemIndex: idx, disabled: entries[idx].item.Disabled})
				}
			}
			return out
		}, func(a, b []commandRow) bool {
			if len(a) != len(b) {
				return false
			}
			for i := range a {
				if a[i].header != b[i].header || a[i].group != b[i].group ||
					a[i].groupID != b[i].groupID || a[i].itemIndex != b[i].itemIndex {
					return false
				}
			}
			return true
		})

		sel := ui.NewSignal(firstSelectable(rows.Peek()))

		var scroll *ui.Node
		done := false
		execute := func(it Item) {
			if it.Disabled || done {
				return
			}
			done = true
			if open.Peek() {
				open.Set(false)
			}
			if it.OnRun != nil {
				it.OnRun()
			}
		}

		listHeight := ui.NewMemo(func() float64 {
			n := len(rows.Get())
			h := float64(n) * rowH
			if h > maxListH {
				h = maxListH
			}
			return h
		})
		empty := ui.NewMemo(func() bool {
			return len(rows.Get()) == 0
		})

		move := func(dir int) bool {
			rs := rows.Peek()
			cur := sel.Peek()
			pos := rowPosition(rs, cur)
			if pos < 0 {
				if dir > 0 {
					pos = -1
				} else {
					pos = len(rs)
				}
			}
			next := -1
			if dir > 0 {
				for i := pos + 1; i < len(rs); i++ {
					if selectableRow(rs[i]) {
						next = i
						break
					}
				}
			} else {
				for i := pos - 1; i >= 0; i-- {
					if selectableRow(rs[i]) {
						next = i
						break
					}
				}
			}
			if next >= 0 {
				sel.Set(rs[next].itemIndex)
				ensureVisible(scroll, next, rowH, listHeight.Peek())
			}
			return true
		}

		body := ui.Column().Key("command-body").FillWidth().Align(ui.AlignStretch).Gap(m.SpaceSM)
		// Returning false only marks the content area as pointer-owned so presses
		// on blank space keep focus in the input instead of moving it to the
		// Dialog card; inner controls still receive their normal press behavior.
		body.OnPointerDown(func(ui.PointerEvent) bool { return false })

		body.Children(func() {
			ui.TextInput(query).
				Key("command-input").
				FillWidth().
				Placeholder(placeholder).
				AccessibilityLabel(inputLabel).
				OnKey(func(ev ui.KeyEvent) bool {
					switch ev.Key {
					case "Down":
						return move(1)
					case "Up":
						return move(-1)
					case "Enter":
						if ev.Repeat {
							return true
						}
						rs := rows.Peek()
						cur := sel.Peek()
						if cur >= 0 && cur < len(entries) && rowPosition(rs, cur) >= 0 {
							execute(entries[cur].item)
						}
						return true
					case "Escape":
						// With Escape disabled the core Dialog stays open; consume the
						// key so the text input keeps focus instead of blurring.
						return opts.DisableEscape
					}
					return false
				})

			scroll = ui.Scroll().
				Key("command-list").
				FillWidth().
				Height(listHeight)

			scroll.Children(func() {
				ui.Each(rows, func(r commandRow) commandRowKey {
					if r.header {
						return commandRowKey{header: true, id: r.groupID}
					}
					return commandRowKey{id: r.itemIndex}
				}, func(row commandRow) {
					if row.header {
						ui.Row().
							Key("command-group-"+strconv.Itoa(row.groupID)).
							FillWidth().
							Height(rowH).
							Align(ui.AlignCenter).
							PadXY(m.SpaceSM, 0).
							Role(ui.AXRoleStaticText).
							AccessibilityLabel(row.group).
							OnPointerDown(func(ui.PointerEvent) bool { return true }).
							Children(func() {
								ui.Text(row.group).
									Foreground(ui.ThemeMuted).
									FontSize(m.FontSizeCaption).
									Bold()
							})
						return
					}

					it := entries[row.itemIndex].item
					fg := ui.ThemeText
					if it.Disabled {
						fg = ui.ThemeMuted
					}
					rowNode := ui.Row().
						Key("command-item-"+strconv.Itoa(row.itemIndex)).
						FillWidth().
						Height(rowH).
						Align(ui.AlignCenter).
						PadXY(m.SpaceSM, 0).
						Gap(m.SpaceSM).
						Radius(m.RadiusSmall).
						Role(ui.AXRoleButton).
						AccessibilityLabel(it.Label)
					if it.Shortcut != "" {
						rowNode.AccessibilityHint(it.Shortcut)
					}
					if it.Disabled {
						rowNode.Disabled(true)
					} else {
						rowNode.OnClick(func() { execute(it) })
					}
					rowNode.Style(
						ui.StyleWhen(ui.Hovered(), ui.Background(ui.ThemeHover)),
						ui.StyleWhen(func() bool { return sel.Get() == row.itemIndex },
							ui.Background(ui.ThemeHover),
							ui.Border(1, ui.ThemeAccent),
						),
					)
					rowNode.Children(func() {
						ui.Text(it.Label).Foreground(fg).Grow(1)
						if it.Shortcut != "" {
							ui.Text(it.Shortcut).
								Foreground(ui.ThemeMuted).
								FontSize(m.FontSizeCaption)
						}
					})
				})
			})

			ui.Show(empty, func() {
				ui.Text(emptyText).
					Key("command-empty").
					FillWidth().
					TextAlign(ui.TextCenter).
					Foreground(ui.ThemeMuted).
					FontSize(m.FontSizeBody).
					PadXY(m.SpaceSM, m.SpaceSM)
			})

			// Registered after Each so its rows effect runs first on filter
			// changes, then the selection resets to the first available item.
			ui.Watch(
				func() string { return rowsSignature(rows.Get()) },
				func(_ string, _ string) {
					rs := rows.Peek()
					idx := firstSelectable(rs)
					sel.Set(idx)
					if scroll != nil {
						scroll.ScrollTo(0)
						if idx >= 0 {
							if pos := rowPosition(rs, idx); pos >= 0 {
								ensureVisible(scroll, pos, rowH, listHeight.Peek())
							}
						}
					}
				},
			)
		})
	})
	return host
}

func entryMatches(e commandEntry, query string) bool {
	if query == "" {
		return true
	}
	if strings.Contains(e.lowerLabel, query) {
		return true
	}
	for _, k := range e.lowerKeywords {
		if strings.Contains(k, query) {
			return true
		}
	}
	return false
}

func selectableRow(r commandRow) bool {
	return !r.header && !r.disabled
}

func firstSelectable(rs []commandRow) int {
	for i := range rs {
		if selectableRow(rs[i]) {
			return rs[i].itemIndex
		}
	}
	return -1
}

func rowPosition(rs []commandRow, itemIndex int) int {
	if itemIndex < 0 {
		return -1
	}
	for i := range rs {
		if !rs[i].header && rs[i].itemIndex == itemIndex {
			return i
		}
	}
	return -1
}

func ensureVisible(scroll *ui.Node, rowPos int, rowH, viewH float64) {
	if scroll == nil || rowPos < 0 || rowH <= 0 || viewH <= 0 {
		return
	}
	top := float64(rowPos) * rowH
	bottom := top + rowH
	y := scroll.ScrollOffset()
	if top < y {
		y = top
	} else if bottom > y+viewH {
		y = bottom - viewH
	}
	if y < 0 {
		y = 0
	}
	if y != scroll.ScrollOffset() {
		scroll.ScrollTo(y)
	}
}

func rowsSignature(rs []commandRow) string {
	var b strings.Builder
	for _, r := range rs {
		if r.header {
			b.WriteByte('h')
			b.WriteString(strconv.Itoa(r.groupID))
		} else {
			b.WriteByte('i')
			b.WriteString(strconv.Itoa(r.itemIndex))
		}
		b.WriteByte(',')
	}
	return b.String()
}
