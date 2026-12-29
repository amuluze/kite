package calendar

import (
	"strconv"
	"time"

	"github.com/amuluze/kite/ui"
)

const (
	calendarDateLayout  = "2006-01-02"
	calendarMonthLayout = "2006-01"
	calendarMinMonthKey = 1*12 + 0
	calendarMaxMonthKey = 9999*12 + 11
)

// CalendarOptions configures Calendar and CalendarString.
// this option type belongs to the opt-in calendar package and may change.
type CalendarOptions struct {
	// Min and Max are optional inclusive YYYY-MM-DD bounds. Malformed bounds or
	// Min after Max panic at construction.
	Min string
	Max string
	// InitialMonth is an optional YYYY-MM month ("2006-01") shown when the bound
	// value is empty, invalid, or outside Min/Max. Malformed values panic.
	InitialMonth string
	// FirstWeekday selects the first column of the grid (default Sunday).
	FirstWeekday time.Weekday
	// Disabled disables the entire calendar.
	Disabled bool
	// Label is the accessibility label of the calendar grid (default "Calendar").
	Label string
	// KeyPrefix prefixes test/automation keys (default "calendar").
	KeyPrefix string
	// OnSelect runs after a date is chosen by pointer, keyboard, or AX press.
	OnSelect func(date string)
}

type calendarConfig struct {
	hasMin, hasMax bool
	min, max       time.Time
	initialMonth   time.Time
	hasInitial     bool
	firstWeekday   time.Weekday
	disabled       bool
	label          string
	prefix         string
	onSelect       func(string)
}

func resolveCalendarOptions(opts []CalendarOptions) calendarConfig {
	var o CalendarOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	cfg := calendarConfig{
		firstWeekday: o.FirstWeekday,
		disabled:     o.Disabled,
		label:        o.Label,
		prefix:       o.KeyPrefix,
		onSelect:     o.OnSelect,
	}
	if cfg.firstWeekday < time.Sunday || cfg.firstWeekday > time.Saturday {
		panic("calendar: FirstWeekday must be between Sunday and Saturday")
	}
	if o.Min != "" {
		d, ok := parseDate(o.Min)
		if !ok {
			panic("calendar: Min must be a strict YYYY-MM-DD date: " + o.Min)
		}
		cfg.min, cfg.hasMin = d, true
	}
	if o.Max != "" {
		d, ok := parseDate(o.Max)
		if !ok {
			panic("calendar: Max must be a strict YYYY-MM-DD date: " + o.Max)
		}
		cfg.max, cfg.hasMax = d, true
	}
	if cfg.hasMin && cfg.hasMax && cfg.min.After(cfg.max) {
		panic("calendar: Min must not be after Max")
	}
	if o.InitialMonth != "" {
		d, ok := parseMonth(o.InitialMonth)
		if !ok {
			panic("calendar: InitialMonth must be a strict YYYY-MM month: " + o.InitialMonth)
		}
		cfg.initialMonth, cfg.hasInitial = d, true
	}
	if cfg.label == "" {
		cfg.label = "Calendar"
	}
	if cfg.prefix == "" {
		cfg.prefix = "calendar"
	}
	return cfg
}

// Calendar renders a month grid bound to a time.Time signal.
// this opt-in component style and API surface may change.
func Calendar(value *ui.Signal[time.Time], opts ...CalendarOptions) *ui.Node {
	cfg := resolveCalendarOptions(opts)
	tSig := value
	if tSig == nil {
		tSig = ui.NewSignal(time.Time{})
	}
	sel := ui.NewSignal(formatDateFromTime(tSig.Peek()))
	lastKey := selectedTimeKey(tSig.Peek())
	lastStr := sel.Peek()
	ui.Watch(func() string { return selectedTimeKey(tSig.Get()) }, func(key, _ string) {
		if key == lastKey {
			return
		}
		lastKey = key
		lastStr = key
		sel.Set(key)
	})
	ui.Watch(sel.Get, func(s, _ string) {
		if s == lastStr {
			return
		}
		lastStr = s
		if d, ok := parseDate(s); ok {
			lastKey = formatDate(d)
			tSig.Set(d)
		} else {
			lastKey = ""
			tSig.Set(time.Time{})
		}
	})
	return buildCalendar(sel, cfg)
}

// CalendarString renders a month grid bound to a YYYY-MM-DD string signal.
// Empty or invalid values are treated as no selected date. Selecting a day
// writes its zero-padded YYYY-MM-DD value to value.
// this opt-in component style and API surface may change.
func CalendarString(value *ui.Signal[string], opts ...CalendarOptions) *ui.Node {
	cfg := resolveCalendarOptions(opts)
	sel := value
	if sel == nil {
		sel = ui.NewSignal("")
	}
	return buildCalendar(sel, cfg)
}

func buildCalendar(sel *ui.Signal[string], cfg calendarConfig) *ui.Node {
	m := ui.DefaultTheme.Metrics
	cellW, cellH := m.ControlHeight, m.ControlHeight

	selectedInRange := func() (time.Time, bool) {
		d, ok := parseDate(sel.Get())
		if !ok || !dateInRange(d, cfg) {
			return time.Time{}, false
		}
		return d, true
	}
	initialView := func() int {
		if d, ok := selectedInRange(); ok {
			return monthKeyOf(d)
		}
		if cfg.hasInitial {
			return monthKeyOf(cfg.initialMonth)
		}
		if cfg.hasMin {
			return monthKeyOf(cfg.min)
		}
		now := time.Now()
		return now.Year()*12 + int(now.Month()) - 1
	}
	viewMonth := ui.NewSignal(clampMonthKey(initialView(), cfg))
	initialActive := firstAllowedInMonth(viewMonth.Peek(), cfg)
	if d, ok := selectedInRange(); ok {
		initialActive = d
		if mk := monthKeyOf(d); mk != viewMonth.Peek() {
			viewMonth.Set(clampMonthKey(mk, cfg))
		}
	}
	active := ui.NewSignal(formatDate(initialActive))

	var root *ui.Node

	setActive := func(d time.Time) {
		d = clampDate(normalizeDate(d), cfg)
		key := formatDate(d)
		active.Set(key)
		if mk := monthKeyOf(d); mk != viewMonth.Peek() {
			viewMonth.Set(clampMonthKey(mk, cfg))
		}
	}
	stepDate := func(delta int) {
		cur, ok := parseDate(active.Get())
		if !ok {
			cur = firstAllowedInMonth(viewMonth.Peek(), cfg)
		}
		setActive(cur.AddDate(0, 0, delta))
	}
	stepMonths := func(delta int) {
		cur, ok := parseDate(active.Get())
		if !ok {
			cur = firstAllowedInMonth(viewMonth.Peek(), cfg)
		}
		setActive(addMonthsClampDay(cur, delta))
	}
	selectDate := func(d time.Time) {
		d = normalizeDate(d)
		if cfg.disabled || !dateInRange(d, cfg) {
			return
		}
		key := formatDate(d)
		if sel.Get() != key {
			sel.Set(key)
		}
		setActive(d)
		if cfg.onSelect != nil {
			cfg.onSelect(key)
		}
	}

	root = ui.Column().
		Key(cfg.prefix+"-root").
		Gap(m.SpaceXS).
		Pad(m.SpaceSM).
		Background(ui.ThemeSurface).
		Border(1, ui.ThemeBorder).
		Radius(m.RadiusLarge).
		Focusable().
		Role(ui.AXRoleGroup).
		AccessibilityLabel(cfg.label).
		AccessibilityValue(func() string { return active.Get() }).
		AccessibilityHint("Use arrow keys to move between dates, PageUp and PageDown to change month, Home and End for month boundaries, and Enter to select").
		Disabled(cfg.disabled).
		Style(ui.StyleWhen(ui.Focused(), ui.Border(2, ui.ThemeFocus)))

	root.OnKey(func(ev ui.KeyEvent) bool {
		if cfg.disabled || !root.IsFocused() {
			return false
		}
		cur, ok := parseDate(active.Get())
		if !ok {
			cur = firstAllowedInMonth(viewMonth.Peek(), cfg)
		}
		switch ev.Key {
		case "Left":
			stepDate(-1)
			return true
		case "Right":
			stepDate(1)
			return true
		case "Up":
			stepDate(-7)
			return true
		case "Down":
			stepDate(7)
			return true
		case "PageUp":
			if ev.Mods&ui.ModShift != 0 {
				stepMonths(-12)
			} else {
				stepMonths(-1)
			}
			return true
		case "PageDown":
			if ev.Mods&ui.ModShift != 0 {
				stepMonths(12)
			} else {
				stepMonths(1)
			}
			return true
		case "Home":
			y, mon := monthFromKey(viewMonth.Peek())
			setActive(time.Date(y, mon, 1, 0, 0, 0, 0, time.UTC))
			return true
		case "End":
			y, mon := monthFromKey(viewMonth.Peek())
			last := time.Date(y, mon, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 1, -1)
			setActive(last)
			return true
		case "Enter", " ":
			selectDate(cur)
			return true
		}
		if ev.Key == "" && ev.Text == " " {
			selectDate(cur)
			return true
		}
		return false
	})

	root.Children(func() {
		minKey, maxKey := navigableMonthRange(cfg)

		header := ui.Row().Gap(m.SpaceXS).Align(ui.AlignCenter)
		header.Children(func() {
			navButton(
				cfg.prefix+"-prev-year", "Previous year", "«",
				func() bool { return cfg.disabled || isAtOrBelowMinMonth(viewMonth.Get(), minKey) },
				func() { stepMonths(-12) },
			)
			navButton(
				cfg.prefix+"-prev-month", "Previous month", "‹",
				func() bool { return cfg.disabled || isAtOrBelowMinMonth(viewMonth.Get(), minKey) },
				func() { stepMonths(-1) },
			)
			ui.Text(func() string {
				y, mon := monthFromKey(viewMonth.Get())
				return time.Date(y, mon, 1, 0, 0, 0, 0, time.UTC).Format("January 2006")
			}).Key(cfg.prefix + "-month-label").
				Grow(1).
				TextAlign(ui.TextCenter).
				FontSize(m.FontSizeBody).
				Foreground(ui.ThemeText).
				Style(ui.FontWeightOf(ui.WeightMedium))
			navButton(
				cfg.prefix+"-next-month", "Next month", "›",
				func() bool { return cfg.disabled || isAtOrAboveMaxMonth(viewMonth.Get(), maxKey) },
				func() { stepMonths(1) },
			)
			navButton(
				cfg.prefix+"-next-year", "Next year", "»",
				func() bool { return cfg.disabled || isAtOrAboveMaxMonth(viewMonth.Get(), maxKey) },
				func() { stepMonths(12) },
			)
		})

		weekdays := ui.Row().Gap(m.SpaceXS)
		weekdays.Children(func() {
			for i := range 7 {
				wd := time.Weekday((int(cfg.firstWeekday) + i) % 7)
				ui.Text(weekdayShort(wd)).
					Width(cellW).
					TextAlign(ui.TextCenter).
					FontSize(m.FontSizeCaption).
					Foreground(ui.ThemeMuted)
			}
		})

		ui.Dynamic(func() {
			y, mon := monthFromKey(viewMonth.Get())
			first := time.Date(y, mon, 1, 0, 0, 0, 0, time.UTC)
			days := daysInMonth(y, mon)
			offset := weekdayIndex(first.Weekday(), cfg.firstWeekday)
			total := offset + days
			weeks := (total + 6) / 7
			day := 1
			for w := range weeks {
				row := ui.Row().Gap(m.SpaceXS)
				row.Children(func() {
					for col := range 7 {
						if w == 0 && col < offset {
							ui.Column().Width(cellW).Height(cellH)
							continue
						}
						if day > days {
							ui.Column().Width(cellW).Height(cellH)
							continue
						}
						d := time.Date(y, mon, day, 0, 0, 0, 0, time.UTC)
						day++
						iso := formatDate(d)
						isSelected := func() bool {
							// Read the selected signal so StyleWhen tracks it.
							return normalizeDateString(sel.Get()) == iso
						}
						isActive := func() bool { return active.Get() == iso }
						disabledDay := cfg.disabled || !dateInRange(d, cfg)

						cell := ui.Column().
							Key(cfg.prefix+"-day-"+iso).
							Width(cellW).
							Height(cellH).
							Center().
							Radius(m.RadiusSmall).
							Background(ui.ThemeBackground).
							Role(ui.AXRoleButton).
							AccessibilityLabel(iso).
							AccessibilityValue(func() string {
								switch {
								case isActive() && isSelected():
									return "Selected, focused"
								case isSelected():
									return "Selected"
								case isActive():
									return "Focused"
								default:
									return ""
								}
							}).
							Disabled(disabledDay).
							Style(
								ui.StyleWhen(ui.Hovered(), ui.Background(ui.ThemeHover)),
								ui.StyleWhen(isSelected, ui.Background(ui.ThemeAccent)),
								ui.StyleWhen(isActive, ui.Border(2, ui.ThemeFocus)),
							).
							OnClick(func() {
								root.RequestFocus()
								selectDate(d)
							})
						cell.Children(func() {
							dayText := ui.Text(strconv.Itoa(d.Day())).
								FontSize(m.FontSizeBody)
							if disabledDay {
								dayText.Foreground(ui.ThemeMuted)
							} else {
								dayText.Foreground(ui.ThemeText).
									Style(ui.StyleWhen(isSelected, ui.Foreground(ui.ThemeOnAccent), ui.FontWeightOf(ui.WeightBold)))
							}
						})
					}
				})
			}
		})

		// Register the external selection watcher after children so its effect is
		// owned by the calendar root's owner scope.
		ui.Watch(func() string {
			if d, ok := selectedInRange(); ok {
				return formatDate(d)
			}
			return ""
		}, func(key, _ string) {
			if key == "" {
				return
			}
			d, ok := parseDate(key)
			if !ok {
				return
			}
			active.Set(key)
			viewMonth.Set(clampMonthKey(monthKeyOf(d), cfg))
		})
	})

	return root
}

func navButton(key, label, glyph string, disabled func() bool, onClick func()) *ui.Node {
	m := ui.DefaultTheme.Metrics
	btn := ui.ButtonBase().
		Key(key).
		Width(m.ControlHeight).
		Height(m.ControlHeight).
		Center().
		Background(ui.ThemeSurface).
		Radius(m.RadiusSmall).
		Role(ui.AXRoleButton).
		AccessibilityLabel(label).
		Style(
			ui.StyleWhen(ui.Hovered(), ui.Background(ui.ThemeHover)),
			ui.StyleWhen(ui.Focused(), ui.Border(2, ui.ThemeFocus)),
			ui.Disabled(disabled),
		).
		OnClick(onClick)
	btn.Children(func() {
		ui.Text(glyph).
			Foreground(ui.ThemeText).
			FontSize(m.FontSizeBody).
			TextAlign(ui.TextCenter)
	})
	return btn
}

func parseDate(s string) (time.Time, bool) {
	t, err := time.Parse(calendarDateLayout, s)
	if err != nil || t.Format(calendarDateLayout) != s {
		return time.Time{}, false
	}
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC), true
}

func parseMonth(s string) (time.Time, bool) {
	t, err := time.Parse(calendarMonthLayout, s)
	if err != nil || t.Format(calendarMonthLayout) != s {
		return time.Time{}, false
	}
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC), true
}

func normalizeDate(t time.Time) time.Time {
	if t.IsZero() {
		return t
	}
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func formatDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return normalizeDate(t).Format(calendarDateLayout)
}

func formatDateFromTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return formatDate(t)
}

func selectedTimeKey(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return formatDate(t)
}

func normalizeDateString(s string) string {
	if d, ok := parseDate(s); ok {
		return formatDate(d)
	}
	return ""
}

func dateInRange(d time.Time, cfg calendarConfig) bool {
	d = normalizeDate(d)
	if cfg.hasMin && d.Before(cfg.min) {
		return false
	}
	if cfg.hasMax && d.After(cfg.max) {
		return false
	}
	return true
}

func clampDate(d time.Time, cfg calendarConfig) time.Time {
	d = normalizeDate(d)
	if cfg.hasMin && d.Before(cfg.min) {
		d = cfg.min
	}
	if cfg.hasMax && d.After(cfg.max) {
		d = cfg.max
	}
	return d
}

func monthKeyOf(t time.Time) int {
	return t.Year()*12 + int(t.Month()) - 1
}

func monthFromKey(key int) (int, time.Month) {
	y := key / 12
	rem := key % 12
	if rem < 0 {
		rem += 12
		y--
	}
	return y, time.Month(rem + 1)
}

func navigableMonthRange(cfg calendarConfig) (int, int) {
	lo, hi := calendarMinMonthKey, calendarMaxMonthKey
	if cfg.hasMin {
		if mk := monthKeyOf(cfg.min); mk > lo {
			lo = mk
		}
	}
	if cfg.hasMax {
		if mk := monthKeyOf(cfg.max); mk < hi {
			hi = mk
		}
	}
	return lo, hi
}

func clampMonthKey(key int, cfg calendarConfig) int {
	lo, hi := navigableMonthRange(cfg)
	if key < lo {
		return lo
	}
	if key > hi {
		return hi
	}
	return key
}

func isAtOrBelowMinMonth(key, minKey int) bool { return key <= minKey }
func isAtOrAboveMaxMonth(key, maxKey int) bool { return key >= maxKey }

func firstAllowedInMonth(viewKey int, cfg calendarConfig) time.Time {
	y, mon := monthFromKey(viewKey)
	d := time.Date(y, mon, 1, 0, 0, 0, 0, time.UTC)
	if cfg.hasMin && d.Before(cfg.min) {
		d = cfg.min
	}
	if cfg.hasMax && d.After(cfg.max) {
		d = cfg.max
	}
	return d
}

func addMonthsClampDay(d time.Time, delta int) time.Time {
	targetKey := monthKeyOf(d) + delta
	y, mon := monthFromKey(targetKey)
	last := daysInMonth(y, mon)
	day := d.Day()
	if day > last {
		day = last
	}
	return time.Date(y, mon, day, 0, 0, 0, 0, time.UTC)
}

func daysInMonth(y int, mon time.Month) int {
	return time.Date(y, mon+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func weekdayIndex(wd, first time.Weekday) int {
	d := int(wd - first)
	if d < 0 {
		d += 7
	}
	return d
}

func weekdayShort(wd time.Weekday) string {
	switch wd {
	case time.Sunday:
		return "Su"
	case time.Monday:
		return "Mo"
	case time.Tuesday:
		return "Tu"
	case time.Wednesday:
		return "We"
	case time.Thursday:
		return "Th"
	case time.Friday:
		return "Fr"
	default:
		return "Sa"
	}
}
