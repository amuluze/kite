package media

import (
	"fmt"
	"strconv"

	"github.com/amuluze/kite/ui"
)

// CarouselItem describes one finite page of a Carousel.
type CarouselItem struct {
	// Label is shown when Content is nil and is used for accessible labels.
	Label string
	// Content builds the page UI inside the page branch when non-nil.
	Content func() *ui.Node
}

// CarouselOptions configures a finite Carousel.
type CarouselOptions struct {
	// Items are the finite pages; an empty list renders no page content.
	Items []CarouselItem
	// Index is an optional selected-page signal; out-of-range values are
	// clamped for display and navigation. A private signal is used when nil.
	Index *ui.Signal[int]
	// Width and Height set the root dimensions in points when > 0.
	Width, Height float64
	// Disabled disables navigation buttons, keyboard navigation and clicks.
	Disabled bool
	// OnChange runs after the selected page index changes through user action.
	OnChange func(int)
	// Label overrides the accessible label ("Carousel" by default).
	Label string
	// Key prefixes child keys ("<key>-prev", "<key>-next", "<key>-page-<i>")
	// and assigns the root node key.
	Key string
}

// Carousel returns a finite page switcher with previous/next
// buttons, numbered index buttons, and Left/Right/Home/End keyboard
// navigation clamped to the page bounds. It mounts only the active page and
// uses no timers or infinite animations. Disabled blocks all input and is
// reflected in AX.
func Carousel(opts CarouselOptions) *ui.Node {
	count := len(opts.Items)
	idx := opts.Index
	if idx == nil {
		idx = ui.NewSignal(0)
	}
	m := ui.DefaultTheme.Metrics

	currentIndex := func() int {
		if count == 0 {
			return -1
		}
		v := idx.Get()
		switch {
		case v < 0:
			return 0
		case v >= count:
			return count - 1
		default:
			return v
		}
	}
	setIndex := func(target int) {
		if opts.Disabled || count == 0 {
			return
		}
		cur := currentIndex()
		target = clampInt(target, 0, count-1)
		if idx.Peek() != target {
			idx.Set(target)
		}
		if target != cur && opts.OnChange != nil {
			opts.OnChange(target)
		}
	}

	label := opts.Label
	if label == "" {
		label = "Carousel"
	}
	root := ui.Column().
		Gap(m.SpaceSM).
		Focusable(!opts.Disabled && count > 0).
		Role(ui.AXRoleGroup).
		AccessibilityLabel(label).
		AccessibilityValue(func() string {
			if count == 0 {
				return "0 of 0"
			}
			return fmt.Sprintf("%d of %d", currentIndex()+1, count)
		}).
		Disabled(opts.Disabled)
	if opts.Width > 0 {
		root.Width(opts.Width)
	}
	if opts.Height > 0 {
		root.Height(opts.Height)
	}
	withKey(root, opts.Key)
	root.OnKey(func(ev ui.KeyEvent) bool {
		if opts.Disabled || count == 0 {
			return false
		}
		switch ev.Key {
		case "Left", "Up":
			setIndex(currentIndex() - 1)
			return true
		case "Right", "Down":
			setIndex(currentIndex() + 1)
			return true
		case "Home":
			setIndex(0)
			return true
		case "End":
			setIndex(count - 1)
			return true
		}
		return false
	})
	root.Children(func() {
		page := ui.Column().FillWidth()
		if opts.Height > 0 {
			page.Grow()
		}
		page.Children(func() {
			for i := range opts.Items {
				item := opts.Items[i]
				pageIdx := i
				ui.Show(func() bool { return currentIndex() == pageIdx }, func() {
					if item.Content != nil {
						item.Content()
						return
					}
					if item.Label != "" {
						ui.Text(item.Label).Foreground(ui.ThemeText)
					}
				})
			}
		})
		controls := ui.Row().FillWidth().Align(ui.AlignCenter).Justify(ui.JustifyCenter).Gap(m.SpaceSM)
		controls.Children(func() {
			prev := ui.Button("Previous").
				Key(childKey(opts.Key, "prev")).
				AccessibilityLabel("Previous page").
				OnClick(func() { setIndex(currentIndex() - 1) }).
				Style(ui.Disabled(func() bool {
					return count == 0 || currentIndex() <= 0
				}))
			_ = prev
			for i := range opts.Items {
				pageIdx := i
				btn := ui.Button(strconv.Itoa(i+1)).
					Key(childKey(opts.Key, fmt.Sprintf("page-%d", i))).
					AccessibilityLabel(fmt.Sprintf("Page %d of %d", i+1, count)).
					OnClick(func() { setIndex(pageIdx) }).
					Style(
						ui.Background(ui.ThemeSurfaceAlt),
						ui.Foreground(ui.ThemeText),
						ui.Radius(m.RadiusSmall),
						ui.StyleWhen(func() bool { return currentIndex() == pageIdx },
							ui.Background(ui.ThemeAccent),
							ui.Foreground(ui.ThemeOnAccent),
						),
					)
				_ = btn
			}
			next := ui.Button("Next").
				Key(childKey(opts.Key, "next")).
				AccessibilityLabel("Next page").
				OnClick(func() { setIndex(currentIndex() + 1) }).
				Style(ui.Disabled(func() bool {
					return count == 0 || currentIndex() >= count-1
				}))
			_ = next
		})
	})
	return root
}
