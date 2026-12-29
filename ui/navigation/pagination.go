package navigation

import (
	"fmt"
	"strconv"

	"github.com/amuluze/kite/ui"
)

// PaginationOptions configures a Pagination control.
type PaginationOptions struct {
	// TotalPages is the number of pages. Values below 1 are clamped to 1.
	TotalPages int
	// Page binds the current 1-based page to an external signal. When nil the
	// component owns an internal signal initialized from DefaultPage.
	Page *ui.Signal[int]
	// DefaultPage sets the initial page when Page is nil. Values are clamped
	// to [1, TotalPages].
	DefaultPage int
	// OnChange runs with the new page when the user changes it.
	OnChange func(page int)
	// Disabled disables every pagination button.
	Disabled bool
	// Label overrides the accessibility label of the pagination group.
	Label string
	// Key assigns a stable key prefix to the root and button nodes.
	Key string
}

// Pagination renders page navigation controls: Previous and Next
// buttons, a button for each page, and a textual "Page X of Y" status. The
// current page is clamped into range, the first and last boundaries disable
// Previous and Next respectively, and the active page is marked by heavier
// weight plus an accessibility value of "current".
func Pagination(opts PaginationOptions) *ui.Node {
	m := metrics()
	total := opts.TotalPages
	if total < 1 {
		total = 1
	}
	page := opts.Page
	if page == nil {
		page = ui.NewSignal(clampInt(opts.DefaultPage, 1, total))
	}
	current := ui.NewMemo(func() int {
		return clampInt(page.Get(), 1, total)
	})
	status := ui.NewMemo(func() string {
		return fmt.Sprintf("Page %d of %d", current.Get(), total)
	})

	setPage := func(next int) {
		next = clampInt(next, 1, total)
		if current.Peek() == next {
			return
		}
		page.Set(next)
		if opts.OnChange != nil {
			opts.OnChange(next)
		}
	}

	root := ui.Row().Key(opts.Key).Gap(m.SpaceXS).Align(ui.AlignCenter).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(defaultLabel(opts.Label, "Pagination")).
		AccessibilityValue(status).
		Disabled(opts.Disabled)
	root.Children(func() {
		prevAction := func() { setPage(current.Peek() - 1) }
		prev := ui.Button("Previous").
			Key(subKey(opts.Key, "-prev")).
			Disabled(opts.Disabled).
			OnClick(prevAction).
			OnKey(func(ev ui.KeyEvent) bool {
				if isActivateSpace(ev) {
					prevAction()
					return true
				}
				return false
			})
		styleButton(prev, m.SpaceSM, m.SpaceXS)
		prev.Style(ui.Disabled(func() bool { return opts.Disabled || current.Get() <= 1 }))

		for p := 1; p <= total; p++ {
			pageNo := p
			activeCond := func() bool { return current.Get() == pageNo }
			selectPage := func() { setPage(pageNo) }
			btn := ui.Button(strconv.Itoa(pageNo)).
				Key(indexedKey(opts.Key, "page", pageNo)).
				Disabled(opts.Disabled).
				AccessibilityValue(func() string {
					if current.Get() == pageNo {
						return "current"
					}
					return ""
				}).
				OnClick(selectPage).
				OnKey(func(ev ui.KeyEvent) bool {
					if isActivateSpace(ev) {
						selectPage()
						return true
					}
					return false
				})
			styleButton(btn, m.SpaceSM, m.SpaceXS)
			conditionalStyle(btn, activeCond,
				ui.Background(ui.ThemeAccent),
				ui.Foreground(ui.ThemeOnAccent),
				ui.FontWeightOf(ui.WeightSemibold),
			)
			btn.Style(ui.StyleWhen(ui.Focused(), ui.BorderWidth(2), ui.BorderColor(ui.ThemeFocus)))
		}

		nextAction := func() { setPage(current.Peek() + 1) }
		next := ui.Button("Next").
			Key(subKey(opts.Key, "-next")).
			Disabled(opts.Disabled).
			OnClick(nextAction).
			OnKey(func(ev ui.KeyEvent) bool {
				if isActivateSpace(ev) {
					nextAction()
					return true
				}
				return false
			})
		styleButton(next, m.SpaceSM, m.SpaceXS)
		next.Style(ui.Disabled(func() bool { return opts.Disabled || current.Get() >= total }))

		ui.Text(status).
			Key(subKey(opts.Key, "-status")).
			FontSize(m.FontSizeCaption).
			Foreground(ui.ThemeMuted)
	})
	return root
}
