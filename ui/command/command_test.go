package command

import (
	"testing"

	"github.com/amuluze/kite/ui"
)

func TestCommandOpenCloseFocusRestoreAndOnClose(t *testing.T) {
	open := ui.NewSignal(false)
	bg := ui.NewSignal("")
	var runs []string
	var reasons []ui.DialogCloseReason
	items := []Item{
		{Label: "Open File", Shortcut: "⌘O", OnRun: func() { runs = append(runs, "open") }},
		{Label: "Save File", Shortcut: "⌘S", OnRun: func() { runs = append(runs, "save") }},
	}
	tt := ui.NewTester(func() {
		ui.TextInput(bg).Key("bg-input").Width(200)
		Command(open, items, Options{
			Title:      "Commands",
			EmptyText:  "Nothing here",
			InputLabel: "Command search",
			Width:      360,
			OnClose:    func(r ui.DialogCloseReason) { reasons = append(reasons, r) },
		})
	}, 600, 500)
	defer tt.Engine().Close()

	if tt.FindKey("command-input") != nil {
		t.Fatal("palette mounted while closed")
	}
	if !tt.ClickKey("bg-input") || tt.FocusedKey() != "bg-input" {
		t.Fatalf("background input not focused: %q", tt.FocusedKey())
	}

	open.Set(true)
	tt.Pump()
	if tt.FindKey("command-input") == nil {
		t.Fatalf("palette did not mount: engine texts=%v", tt.Texts())
	}
	for _, s := range []string{"Commands", "Open File", "Save File"} {
		if !tt.HasText(s) {
			t.Fatalf("missing text %q in %v", s, tt.Texts())
		}
	}
	if tt.FocusedKey() != "command-input" {
		t.Fatalf("input should take initial focus, got %q", tt.FocusedKey())
	}

	// Tab and Shift+Tab keep focus trapped inside the modal dialog.
	for i := 0; i < 6; i++ {
		tt.Press("Tab")
		if k := tt.FocusedKey(); k != "command-input" && k != "ui-dialog-card" {
			t.Fatalf("Tab #%d escaped dialog focus: %q", i, k)
		}
	}
	for i := 0; i < 6; i++ {
		tt.PressWithMods("Tab", ui.ModShift)
		if k := tt.FocusedKey(); k != "command-input" && k != "ui-dialog-card" {
			t.Fatalf("Shift+Tab #%d escaped dialog focus: %q", i, k)
		}
	}
	if tt.FocusedKey() != "command-input" && !tt.ClickKey("command-input") {
		t.Fatal("could not focus command input")
	}
	tt.Type("save")
	if !tt.HasText("Save File") || tt.HasText("Open File") {
		t.Fatalf("typed filter not applied: %v", tt.Texts())
	}

	tt.Press("Escape")
	tt.Pump()
	if open.Peek() {
		t.Fatal("Escape should close palette")
	}
	if len(reasons) != 1 || reasons[0] != ui.DialogClosedEscape {
		t.Fatalf("OnClose reasons = %v, want [escape]", reasons)
	}
	if tt.FocusedKey() != "bg-input" {
		t.Fatalf("focus should restore to background input, got %q", tt.FocusedKey())
	}
	if len(runs) != 0 {
		t.Fatalf("Escape must not run items: %v", runs)
	}

	// Reopening resets the query and shows all items again.
	open.Set(true)
	tt.Pump()
	ax := tt.FindAX(ui.AXRoleTextField, "Command search")
	if len(ax) != 1 || ax[0].Value != "" {
		t.Fatalf("input AX after reopen = %+v, want empty value", ax)
	}
	if !tt.HasText("Open File") || !tt.HasText("Save File") {
		t.Fatalf("reopen should reset filter: %v", tt.Texts())
	}

	// Clicking the scrim outside the card closes with DialogClosedScrim.
	tt.Click(5, 5)
	tt.Pump()
	if open.Peek() {
		t.Fatal("scrim click should close palette")
	}
	if len(reasons) != 2 || reasons[1] != ui.DialogClosedScrim {
		t.Fatalf("OnClose reasons = %v, want second scrim close", reasons)
	}
	if tt.FocusedKey() != "bg-input" {
		t.Fatalf("focus should restore after scrim close, got %q", tt.FocusedKey())
	}
}

func TestCommandFilteringEmptyAndDisabledSelection(t *testing.T) {
	open := ui.NewSignal(false)
	var runs []string
	items := []Item{
		{Label: "Save File", Keywords: []string{"export", "write"}, OnRun: func() { runs = append(runs, "save") }},
		{Label: "Open File", Keywords: []string{"import"}, OnRun: func() { runs = append(runs, "open") }},
		{Label: "Delete File", Disabled: true, OnRun: func() { runs = append(runs, "delete") }},
		{Label: "Close Window", Keywords: []string{"exit"}, OnRun: func() { runs = append(runs, "close") }},
	}
	tt := ui.NewTester(func() {
		Command(open, items, Options{Title: "Palette", EmptyText: "No matching commands", Width: 360})
	}, 600, 500)
	defer tt.Engine().Close()

	open.Set(true)
	tt.Pump()
	if tt.FocusedKey() != "command-input" {
		t.Fatalf("input not focused: %q", tt.FocusedKey())
	}
	for _, s := range []string{"Save File", "Open File", "Delete File", "Close Window"} {
		if !tt.HasText(s) {
			t.Fatalf("initial view missing %q: %v", s, tt.Texts())
		}
	}

	clearQuery := func() {
		tt.PressWithMods("a", ui.ModCmd)
		tt.Press("Backspace")
	}

	// Case-insensitive substring on Label.
	tt.Type("SAVE")
	if !tt.HasText("Save File") || tt.HasText("Open File") || tt.HasText("Delete File") {
		t.Fatalf("label filter failed: %v", tt.Texts())
	}

	// Cleared query shows everything again.
	clearQuery()
	for _, s := range []string{"Save File", "Open File", "Delete File", "Close Window"} {
		if !tt.HasText(s) {
			t.Fatalf("cleared filter missing %q: %v", s, tt.Texts())
		}
	}

	// Case-insensitive substring on Keywords.
	tt.Type("EXPORT")
	if !tt.HasText("Save File") || tt.HasText("Open File") || tt.HasText("Close Window") {
		t.Fatalf("keyword filter failed: %v", tt.Texts())
	}
	clearQuery()
	tt.Type("exit")
	if !tt.HasText("Close Window") || tt.HasText("Save File") {
		t.Fatalf("keyword exit filter failed: %v", tt.Texts())
	}

	// No matches shows the empty hint, removes rows, and keys are harmless.
	clearQuery()
	tt.Type("zzzz")
	if !tt.HasText("No matching commands") || tt.HasText("Save File") {
		t.Fatalf("empty results UI wrong: %v", tt.Texts())
	}
	if len(tt.FindAX(ui.AXRoleButton, "Save File")) != 0 {
		t.Fatal("filtered-out row still present in AX snapshot")
	}
	tt.Press("Down")
	tt.Press("Up")
	tt.Press("Enter")
	tt.Pump()
	if !open.Peek() || len(runs) != 0 {
		t.Fatalf("empty palette should ignore navigation/Enter: open=%v runs=%v", open.Peek(), runs)
	}
	if !tt.HasText("No matching commands") {
		t.Fatalf("empty hint disappeared: %v", tt.Texts())
	}

	// Clearing restores all items and the initial selection is Save File.
	clearQuery()
	if !tt.HasText("Save File") || tt.HasText("No matching commands") {
		t.Fatalf("clear after empty failed: %v", tt.Texts())
	}
	tt.Press("Down") // Open File
	tt.Press("Down") // Close Window, skipping disabled Delete File
	tt.Press("Down") // clamped at Close Window
	tt.Press("Up")   // Open File
	tt.Press("Up")   // Save File
	tt.Press("Up")   // clamped at Save File
	tt.Press("Enter")
	tt.Pump()
	if open.Peek() {
		t.Fatal("Enter should close palette after running")
	}
	if len(runs) != 1 || runs[0] != "save" {
		t.Fatalf("runs = %v, want exactly [save]", runs)
	}
}

func TestCommandDisabledSkipAndRunOnce(t *testing.T) {
	open := ui.NewSignal(false)
	runs := map[string]int{}
	items := []Item{
		{Label: "Disabled First", Disabled: true, OnRun: func() { runs["disabled"]++ }},
		{Label: "Alpha", OnRun: func() { runs["alpha"]++ }},
		{Label: "Beta Disabled", Disabled: true, OnRun: func() { runs["beta"]++ }},
		{Label: "Gamma", OnRun: func() { runs["gamma"]++ }},
	}
	tt := ui.NewTester(func() {
		Command(open, items, Options{Title: "Palette", Width: 360})
	}, 600, 500)
	defer tt.Engine().Close()

	open.Set(true)
	tt.Pump()
	// Initial selection skips the leading disabled item and runs Alpha.
	tt.Press("Enter")
	tt.Pump()
	if open.Peek() || runs["alpha"] != 1 || runs["gamma"] != 0 {
		t.Fatalf("initial Enter: open=%v runs=%v", open.Peek(), runs)
	}
	// Enter after close must not run anything again.
	tt.Press("Enter")
	tt.Pump()
	if runs["alpha"] != 1 {
		t.Fatalf("callback fired more than once: %v", runs)
	}

	// Down skips the disabled Beta and lands on Gamma.
	open.Set(true)
	tt.Pump()
	tt.Press("Down")
	tt.Press("Enter")
	tt.Pump()
	if open.Peek() || runs["gamma"] != 1 || runs["beta"] != 0 {
		t.Fatalf("disabled skip failed: open=%v runs=%v", open.Peek(), runs)
	}

	// Filter to only disabled results: navigation and Enter are no-ops.
	open.Set(true)
	tt.Pump()
	tt.Type("disabled")
	tt.Press("Down")
	tt.Press("Up")
	tt.Press("Enter")
	tt.Pump()
	if !open.Peek() || runs["disabled"] != 0 || runs["beta"] != 0 {
		t.Fatalf("disabled-only results must not run: open=%v runs=%v", open.Peek(), runs)
	}
	// Clicking a disabled row must not run or close.
	tt.ClickKey("command-item-0")
	tt.Pump()
	if !open.Peek() || runs["disabled"] != 0 {
		t.Fatalf("disabled click response: open=%v runs=%v", open.Peek(), runs)
	}
	if tt.FocusedKey() != "command-input" {
		t.Fatalf("disabled click moved focus: %q", tt.FocusedKey())
	}
	tt.Press("Escape")
	tt.Pump()
	if open.Peek() {
		t.Fatal("Escape did not close")
	}
}

func TestCommandGroupingShortcutAccessibilityAndPointer(t *testing.T) {
	open := ui.NewSignal(false)
	var runs []string
	items := []Item{
		{Label: "Open File", Group: "File", Shortcut: "⌘O", OnRun: func() { runs = append(runs, "open") }},
		{Label: "Save File", Group: "File", Shortcut: "⌘S", OnRun: func() { runs = append(runs, "save") }},
		{Label: "Undo", Group: "Edit", Shortcut: "⌘Z", OnRun: func() { runs = append(runs, "undo") }},
		{Label: "Redo", Group: "Edit", Disabled: true, OnRun: func() { runs = append(runs, "redo") }},
	}
	tt := ui.NewTester(func() {
		Command(open, items, Options{Title: "Palette", Width: 360})
	}, 600, 500)
	defer tt.Engine().Close()

	open.Set(true)
	tt.Pump()
	for _, s := range []string{"File", "Edit", "Open File", "Save File", "Undo", "Redo", "⌘O", "⌘S", "⌘Z"} {
		if !tt.HasText(s) {
			t.Fatalf("missing grouped/shortcut text %q: %v", s, tt.Texts())
		}
	}

	inputAX := tt.FindAX(ui.AXRoleTextField, "Command input")
	if len(inputAX) != 1 {
		t.Fatalf("command input AX = %+v", inputAX)
	}
	rowAX := tt.FindAX(ui.AXRoleButton, "Open File")
	if len(rowAX) != 1 || !rowAX[0].Enabled || rowAX[0].Hint != "⌘O" {
		t.Fatalf("Open File AX = %+v", rowAX)
	}
	disabledAX := tt.FindAX(ui.AXRoleButton, "Redo")
	if len(disabledAX) != 1 || disabledAX[0].Enabled {
		t.Fatalf("Redo AX = %+v, want disabled", disabledAX)
	}
	if len(tt.FindAX(ui.AXRoleStaticText, "File")) == 0 {
		t.Fatal("group heading missing from AX snapshot")
	}

	// Clicking a group heading does not run, close, or move focus.
	if !tt.ClickKey("command-group-0") {
		t.Fatal("could not click group heading")
	}
	tt.Pump()
	if !open.Peek() || len(runs) != 0 || tt.FocusedKey() != "command-input" {
		t.Fatalf("group click effect: open=%v runs=%v focus=%q", open.Peek(), runs, tt.FocusedKey())
	}

	// Pointer click on an enabled row runs it once and closes.
	if !tt.ClickKey("command-item-1") {
		t.Fatal("could not click Save File row")
	}
	tt.Pump()
	if open.Peek() || len(runs) != 1 || runs[0] != "save" {
		t.Fatalf("row click: open=%v runs=%v", open.Peek(), runs)
	}

	// AX press on a row runs its command and closes.
	open.Set(true)
	tt.Pump()
	if !tt.PressAX(ui.AXRoleButton, "Undo") {
		t.Fatal("AX press on Undo row failed")
	}
	tt.Pump()
	if open.Peek() || len(runs) != 2 || runs[1] != "undo" {
		t.Fatalf("AX press: open=%v runs=%v", open.Peek(), runs)
	}
}

func TestCommandKeyboardNavigationScrolls(t *testing.T) {
	open := ui.NewSignal(false)
	items := make([]Item, 20)
	for i := range items {
		name := "Command " + string(rune('A'+i))
		items[i] = Item{Label: name, OnRun: func() {}}
	}
	tt := ui.NewTester(func() {
		Command(open, items, Options{Title: "Palette", Width: 360, MaxListHeight: 90})
	}, 600, 500)
	defer tt.Engine().Close()

	open.Set(true)
	tt.Pump()
	scroll := tt.FindKey("command-list")
	if scroll == nil {
		t.Fatal("missing command list")
	}
	for i := 0; i < 8; i++ {
		tt.Press("Down")
	}
	tt.Pump()
	if off := scroll.ScrollOffset(); off <= 0 {
		t.Fatalf("selection did not scroll into view: offset=%v", off)
	}
	if off := scroll.ScrollOffset(); off < 8*30+30-90-0.01 {
		t.Fatalf("scroll offset too small to reveal row 8: %v", off)
	}
	for i := 0; i < 8; i++ {
		tt.Press("Up")
	}
	tt.Pump()
	if off := scroll.ScrollOffset(); off != 0 {
		t.Fatalf("moving selection back to first row should scroll to top, got %v", off)
	}
}

func TestCommandDisableEscapeAndOutsideClose(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		Command(open, []Item{{Label: "Only", OnRun: func() {}}}, Options{
			Title:               "Palette",
			Width:               360,
			DisableEscape:       true,
			DisableOutsideClose: true,
		})
	}, 600, 500)
	defer tt.Engine().Close()

	open.Set(true)
	tt.Pump()
	tt.Press("Escape")
	tt.Pump()
	if !open.Peek() || tt.FindKey("command-input") == nil {
		t.Fatal("DisableEscape must keep palette open")
	}
	tt.Click(5, 5)
	tt.Pump()
	if !open.Peek() || tt.FindKey("command-input") == nil {
		t.Fatal("DisableOutsideClose must keep palette open on scrim press")
	}
	if tt.FocusedKey() != "command-input" {
		t.Fatalf("scrim press should not move focus, got %q", tt.FocusedKey())
	}
	open.Set(false)
	tt.Pump()
	if open.Peek() || tt.FindKey("command-input") != nil {
		t.Fatal("external close did not dismiss palette")
	}
}
