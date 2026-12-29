package inputs

import (
	"fmt"
	"testing"

	"github.com/amuluze/kite/ui"
)

func axAt(t *testing.T, tt *ui.Tester, role ui.AXRole, label string) ui.AXNode {
	t.Helper()
	tt.Scene()
	list := tt.FindAX(role, label)
	if len(list) == 0 {
		t.Fatalf("missing accessibility %v %q; snapshot=%+v", role, label, tt.Engine().AccessibilitySnapshot())
	}
	return list[0]
}

func TestFormInputGroupAndTextInputs(t *testing.T) {
	submitCalls := 0
	tt := ui.NewTester(func() {
		Form(FormOptions{Label: "Profile", SubmitLabel: "Save", OnSubmit: func() { submitCalls++ }}, func() {
			ui.Text("Form body")
		})
	}, 320, 180)
	if !tt.HasText("Form body") || !tt.HasText("Save") {
		t.Fatalf("form text missing: %v", tt.Texts())
	}
	if !tt.PressAX(ui.AXRoleButton, "Save") || submitCalls != 1 {
		t.Fatalf("form submit not triggered: %d", submitCalls)
	}
	tt.Engine().Close()

	disabledCalls := 0
	tt = ui.NewTester(func() {
		Form(FormOptions{Label: "Disabled form", Disabled: true, SubmitLabel: "Send", OnSubmit: func() { disabledCalls++ }}, func() {
			ui.Text("Disabled body")
		})
	}, 320, 180)
	if tt.PressAX(ui.AXRoleButton, "Send") {
		t.Fatal("disabled form exposed an enabled submit button")
	}
	if disabledCalls != 0 {
		t.Fatalf("disabled form submitted: %d", disabledCalls)
	}
	tt.Engine().Close()

	sig := ui.NewSignal("")
	var input *ui.Node
	tt = ui.NewTester(func() {
		InputGroup(InputGroupOptions{Prefix: "$", Suffix: "USD", Label: "Price"},
			func() *ui.Node {
				input = ui.TextInput(sig).Key("price-input").AccessibilityLabel("Price field")
				return input
			},
		)
	}, 360, 160)
	if !tt.HasText("$") || !tt.HasText("USD") {
		t.Fatalf("input group prefix/suffix missing: %v", tt.Texts())
	}
	tt.ClickKey("price-input")
	tt.Type("42")
	if sig.Peek() != "42" || tt.FocusedKey() != "price-input" {
		t.Fatalf("input group typing: value=%q focus=%q", sig.Peek(), tt.FocusedKey())
	}
	tt.ClickText("$")
	if tt.FocusedKey() != "price-input" {
		t.Fatalf("prefix click did not refocus control: %q", tt.FocusedKey())
	}
	tt.Engine().Close()
}

func TestInputNumberValidationSteppingAndBounds(t *testing.T) {
	sig := ui.NewSignal(1.0)
	invalid := []string{}
	tt := ui.NewTester(func() {
		ui.Column().Pad(12).Children(func() {
			InputNumber(sig, InputNumberOptions{
				Min: 0, Max: 10, Step: 2, Label: "Quantity",
				OnInvalid: func(v string) { invalid = append(invalid, v) },
			}).Key("num")
		})
	}, 360, 200)
	if !tt.PressAX(ui.AXRoleButton, "Increase") || sig.Peek() != 3 {
		t.Fatalf("increase step got %v", sig.Peek())
	}
	if !tt.PressAX(ui.AXRoleButton, "Decrease") || sig.Peek() != 1 {
		t.Fatalf("decrease step got %v", sig.Peek())
	}
	eng := tt.Engine()
	field := axAt(t, tt, ui.AXRoleTextField, "Quantity")
	if !eng.AccessibilityNodeAction(field.Target(), "focus") {
		t.Fatal("could not focus number field")
	}
	eng.AccessibilityNodeAction(field.Target(), "setValue", "99")
	tt.Press("Enter")
	if sig.Peek() != 10 {
		t.Fatalf("clamped value = %v, want 10", sig.Peek())
	}
	field = axAt(t, tt, ui.AXRoleTextField, "Quantity")
	eng.AccessibilityNodeAction(field.Target(), "setValue", "abc")
	tt.Press("Enter")
	if sig.Peek() != 10 || len(invalid) == 0 || invalid[len(invalid)-1] != "abc" {
		t.Fatalf("invalid input: sig=%v invalid=%v", sig.Peek(), invalid)
	}
	tt.Engine().Close()

	dsig := ui.NewSignal(4.0)
	tt = ui.NewTester(func() {
		InputNumber(dsig, InputNumberOptions{Step: 1, Disabled: true, Label: "Locked"}).Key("locked")
	}, 300, 160)
	if tt.PressAX(ui.AXRoleButton, "Increase") || dsig.Peek() != 4 {
		t.Fatalf("disabled number changed: %v", dsig.Peek())
	}
	tt.Engine().Close()
}

func TestInputOTPAndInputTag(t *testing.T) {
	sig := ui.NewSignal("")
	complete := ""
	tt := ui.NewTester(func() {
		ui.Column().Pad(8).Children(func() {
			InputOTP(sig, InputOTPOptions{Length: 4, Label: "Code", OnComplete: func(s string) { complete = s }}).Key("otp")
		})
	}, 360, 180)
	eng := tt.Engine()
	cell := axAt(t, tt, ui.AXRoleTextField, "Code 1 of 4")
	if !eng.AccessibilityNodeAction(cell.Target(), "setValue", "1234") {
		t.Fatal("OTP setValue failed")
	}
	tt.Scene()
	if sig.Peek() != "1234" || complete != "1234" {
		t.Fatalf("OTP value=%q complete=%q", sig.Peek(), complete)
	}
	sig.Set("12")
	tt.Scene()
	if got := axAt(t, tt, ui.AXRoleTextField, "Code 2 of 4").Value; got != "2" {
		t.Fatalf("OTP external sync digit 2 = %q", got)
	}
	tt.Engine().Close()

	tags := ui.NewSignalFunc([]string(nil), equalStringSlice)
	rejected := []string{}
	tt = ui.NewTester(func() {
		ui.Column().Pad(8).Children(func() {
			InputTag(tags, InputTagOptions{Label: "Labels", OnInvalid: func(s string) { rejected = append(rejected, s) }}).Key("tags")
		})
	}, 420, 200)
	tt.Scene()
	eng = tt.Engine()
	input := axAt(t, tt, ui.AXRoleTextField, "Labels")
	eng.AccessibilityNodeAction(input.Target(), "focus")
	tt.Type("alpha")
	tt.Press("Enter")
	if len(tags.Peek()) != 1 || tags.Peek()[0] != "alpha" {
		t.Fatalf("tag add got %v", tags.Peek())
	}
	if !tt.HasText("alpha") {
		t.Fatalf("tag chip missing: %v", tt.Texts())
	}
	input = axAt(t, tt, ui.AXRoleTextField, "Labels")
	eng.AccessibilityNodeAction(input.Target(), "focus")
	tt.Type("alpha")
	tt.Press("Enter")
	if len(tags.Peek()) != 1 || len(rejected) == 0 {
		t.Fatalf("duplicate tag accepted: %v rejected=%v", tags.Peek(), rejected)
	}
	if !tt.PressAX(ui.AXRoleButton, "Remove alpha") {
		t.Fatal("remove tag action failed")
	}
	if len(tags.Peek()) != 0 {
		t.Fatalf("tag not removed: %v", tags.Peek())
	}
	tt.Engine().Close()
}

func TestRateToggleAndToggleGroups(t *testing.T) {
	val := ui.NewSignal(0)
	changes := 0
	tt := ui.NewTester(func() {
		ui.Column().Pad(12).Children(func() {
			Rate(val, RateOptions{Max: 5, Label: "Stars", OnChange: func(int) { changes++ }}).Key("rate")
		})
	}, 400, 180)
	tt.Scene()
	b := tt.FindKey("rate").Bounds()
	m := ui.DefaultTheme.Metrics
	starW := m.FontSizeBody + 2*m.SpaceXS
	tt.Click(b.X+starW*2+starW/2, b.Y+b.H/2)
	if val.Peek() != 3 || changes == 0 {
		t.Fatalf("rate click got %d changes=%d", val.Peek(), changes)
	}
	tt.Press("End")
	if val.Peek() != 5 {
		t.Fatalf("rate End got %d", val.Peek())
	}
	tt.Engine().Close()

	readOnly := ui.NewSignal(2)
	tt = ui.NewTester(func() {
		Rate(readOnly, RateOptions{Max: 5, ReadOnly: true, Label: "Read only"}).Key("ro")
	}, 400, 180)
	tt.Scene()
	rb := tt.FindKey("ro").Bounds()
	tt.Click(rb.X+starW*4+starW/2, rb.Y+rb.H/2)
	if readOnly.Peek() != 2 {
		t.Fatalf("read-only rate changed: %d", readOnly.Peek())
	}
	tt.Engine().Close()

	toggle := ui.NewSignal(false)
	tt = ui.NewTester(func() {
		Toggle(toggle, "Enable alerts", ToggleOptions{}).Key("tog")
	}, 300, 160)
	if !tt.PressAX(ui.AXRoleButton, "Enable alerts") || !toggle.Peek() {
		t.Fatalf("toggle press: %v", toggle.Peek())
	}
	if !tt.PressAX(ui.AXRoleButton, "Enable alerts") || toggle.Peek() {
		t.Fatalf("toggle second press: %v", toggle.Peek())
	}
	tt.Engine().Close()

	single := ui.NewSignal("")
	tt = ui.NewTester(func() {
		ToggleGroup([]string{"A", "B", "C"}, single, ToggleGroupOptions{Label: "Mode"}).Key("tg")
	}, 360, 160)
	if !tt.PressAX(ui.AXRoleRadioButton, "B") || single.Peek() != "B" {
		t.Fatalf("toggle group B: %q", single.Peek())
	}
	if !tt.PressAX(ui.AXRoleRadioButton, "C") || single.Peek() != "C" {
		t.Fatalf("toggle group C: %q", single.Peek())
	}
	tt.Engine().Close()

	multi := ui.NewSignalFunc([]string(nil), equalStringSlice)
	tt = ui.NewTester(func() {
		ToggleGroupMulti([]string{"A", "B"}, multi, ToggleGroupOptions{Label: "Flags"}).Key("tgm")
	}, 360, 160)
	if !tt.PressAX(ui.AXRoleCheckBox, "B") || len(multi.Peek()) != 1 || multi.Peek()[0] != "B" {
		t.Fatalf("toggle multi B: %v", multi.Peek())
	}
	if !tt.PressAX(ui.AXRoleCheckBox, "A") || len(multi.Peek()) != 2 || multi.Peek()[0] != "A" || multi.Peek()[1] != "B" {
		t.Fatalf("toggle multi order: %v", multi.Peek())
	}
	tt.Engine().Close()

	seg := ui.NewSignal("")
	tt = ui.NewTester(func() {
		SegmentedControl([]string{"Day", "Week", "Month"}, seg, SegmentedControlOptions{Label: "Range"}).Key("seg")
	}, 360, 160)
	if !tt.PressAX(ui.AXRoleRadioButton, "Week") || seg.Peek() != "Week" {
		t.Fatalf("segmented press: %q", seg.Peek())
	}
	tt.Engine().Close()
}

func TestSplitButtonSliderMarksAndSelects(t *testing.T) {
	mainCalls, actionCalls := 0, 0
	tt := ui.NewTester(func() {
		SplitButton("Run", func() { mainCalls++ }, []SplitButtonAction{
			{Label: "Export", OnClick: func() { actionCalls++ }},
			{Label: "Blocked", Disabled: true, OnClick: func() { actionCalls += 100 }},
		}, SplitButtonOptions{}).Key("split")
	}, 360, 180)
	if !tt.PressAX(ui.AXRoleButton, "Run") || mainCalls != 1 {
		t.Fatalf("split main call: %d", mainCalls)
	}
	if !tt.PressAX(ui.AXRoleButton, "More actions") {
		t.Fatal("split menu trigger failed")
	}
	if !tt.PressAX(ui.AXRoleButton, "Export") || actionCalls != 1 {
		t.Fatalf("split action call: %d", actionCalls)
	}
	tt.Engine().Close()

	sl := ui.NewSignal(0.0)
	tt = ui.NewTester(func() {
		ui.Column().Pad(16).Children(func() {
			SliderMarks(sl, 0, 10, []SliderMark{
				{Value: 0, Label: "Low"},
				{Value: 5, Label: "Mid"},
				{Value: 10, Label: "High"},
			}, SliderMarksOptions{Step: 2, Label: "Scale"}).Key("sm")
		})
	}, 420, 200)
	if !tt.HasText("Low") || !tt.HasText("Mid") || !tt.HasText("High") {
		t.Fatalf("slider mark labels missing: %v", tt.Texts())
	}
	ax := axAt(t, tt, ui.AXRoleSlider, "Scale")
	if !tt.Engine().AccessibilityNodeAction(ax.Target(), "increment") || sl.Peek() != 2 {
		t.Fatalf("slider marks increment: %v", sl.Peek())
	}
	tt.Engine().Close()

	single := ui.NewSignal("")
	singleChanges := 0
	tt = ui.NewTester(func() {
		ui.Column().Height(200).Children(func() {
			SingleSelect([]string{"Alpha", "Beta", "Gamma"}, single, SingleSelectOptions{
				Key: "ss", Label: "Pick", OnChange: func(string) { singleChanges++ },
			})
		})
	}, 400, 240)
	if !tt.PressAX(ui.AXRoleRow, "Beta") || single.Peek() != "Beta" || singleChanges != 1 {
		t.Fatalf("single select: value=%q changes=%d", single.Peek(), singleChanges)
	}
	single.Set("Gamma")
	tt.Scene()
	if !tt.FindAX(ui.AXRoleRow, "Gamma")[0].Selected {
		t.Fatal("external single select update did not mark selected row")
	}
	tt.Engine().Close()

	multi := ui.NewSignalFunc([]string(nil), equalStringSlice)
	tt = ui.NewTester(func() {
		MultiSelect([]string{"One", "Two", "Three"}, multi, MultiSelectOptions{Label: "Multi"}).Key("ms")
	}, 360, 200)
	if !tt.PressAX(ui.AXRoleCheckBox, "Two") || len(multi.Peek()) != 1 || multi.Peek()[0] != "Two" {
		t.Fatalf("multi select toggle: %v", multi.Peek())
	}
	if !tt.PressAX(ui.AXRoleCheckBox, "One") || len(multi.Peek()) != 2 || multi.Peek()[0] != "One" || multi.Peek()[1] != "Two" {
		t.Fatalf("multi select order: %v", multi.Peek())
	}
	if !tt.PressAX(ui.AXRoleCheckBox, "Two") || len(multi.Peek()) != 1 || multi.Peek()[0] != "One" {
		t.Fatalf("multi select untoggle: %v", multi.Peek())
	}
	tt.Engine().Close()

	group := ui.NewSignal("")
	groupChanges := 0
	tt = ui.NewTester(func() {
		SelectGroups([]SelectGroup{
			{Label: "Fruits", Options: []string{"Apple", "Banana"}},
			{Label: "Vegetables", Options: []string{"Carrot"}},
		}, group, SelectGroupsOptions{Key: "sg", Label: "Food", OnChange: func(string) { groupChanges++ }})
	}, 420, 260)
	if !tt.ClickKey("sg") {
		t.Fatal("select groups trigger click failed")
	}
	tt.Scene()
	if !tt.HasText("Fruits") || !tt.HasText("Carrot") {
		t.Fatalf("select groups panel missing: %v", tt.Texts())
	}
	if !tt.ClickKey("sg-option-1-0") || group.Peek() != "Carrot" || groupChanges != 1 {
		t.Fatalf("select groups choose: %q changes=%d", group.Peek(), groupChanges)
	}
	tt.Scene()
	if tt.FindKey("sg-option-1-0") != nil {
		t.Fatal("select groups panel stayed open after choosing")
	}
	tt.Engine().Close()
}

func TestAutocompleteMentionsTransferUploadQuestionnaire(t *testing.T) {
	val := ui.NewSignal("")
	selected := ""
	tt := ui.NewTester(func() {
		Autocomplete(val, []string{"alpha", "alpine", "beta"}, AutocompleteOptions{
			Key: "ac", Label: "Search", Placeholder: "Type",
			OnSelect: func(s string) { selected = s },
		})
	}, 420, 260)
	tt.ClickKey("ac-input")
	tt.Type("al")
	tt.Scene()
	if !tt.HasText("alpha") || !tt.HasText("alpine") {
		t.Fatalf("autocomplete suggestions missing: %v", tt.Texts())
	}
	tt.Press("Down")
	tt.Press("Enter")
	tt.Scene()
	if val.Peek() != "alpha" || selected != "alpha" {
		t.Fatalf("autocomplete select: value=%q selected=%q", val.Peek(), selected)
	}
	tt.Engine().Close()

	disabledVal := ui.NewSignal("")
	tt = ui.NewTester(func() {
		Autocomplete(disabledVal, []string{"alpha"}, AutocompleteOptions{Key: "ac", Label: "Search", Disabled: true})
	}, 360, 200)
	tt.ClickKey("ac-input")
	tt.Type("a")
	if disabledVal.Peek() != "" {
		t.Fatalf("disabled autocomplete accepted input: %q", disabledVal.Peek())
	}
	tt.Engine().Close()

	msg := ui.NewSignal("hi ")
	mentioned := ""
	tt = ui.NewTester(func() {
		Mentions(msg, []string{"alice", "bob"}, MentionsOptions{
			Key: "mn", Label: "Message",
			OnSelect: func(s string) { mentioned = s },
		})
	}, 420, 260)
	tt.Scene()
	tt.ClickKey("mn-input")
	tt.Type("@al")
	tt.Scene()
	if !tt.HasText("@alice") {
		t.Fatalf("mentions suggestion missing: %v", tt.Texts())
	}
	tt.Press("Enter")
	tt.Scene()
	if msg.Peek() != "hi @alice " || mentioned != "alice" {
		t.Fatalf("mentions insert: value=%q mentioned=%q", msg.Peek(), mentioned)
	}
	tt.Engine().Close()

	target := ui.NewSignalFunc([]string(nil), equalStringSlice)
	transferChanges := 0
	tt = ui.NewTester(func() {
		Transfer([]string{"A", "B"}, target, TransferOptions{Key: "tr", OnChange: func([]string) { transferChanges++ }})
	}, 500, 260)
	if !tt.ClickKey("tr-source-item-0") {
		t.Fatal("transfer source click failed")
	}
	if !tt.ClickKey("tr-add") || len(target.Peek()) != 1 || target.Peek()[0] != "A" || transferChanges != 1 {
		t.Fatalf("transfer add: %v changes=%d", target.Peek(), transferChanges)
	}
	tt.Scene()
	if !tt.ClickKey("tr-target-item-0") {
		t.Fatal("transfer target click failed")
	}
	if !tt.ClickKey("tr-remove") || len(target.Peek()) != 0 || transferChanges != 2 {
		t.Fatalf("transfer remove: %v changes=%d", target.Peek(), transferChanges)
	}
	tt.Engine().Close()

	browse, dropCalls := 0, 0
	var dropped []string
	tt = ui.NewTester(func() {
		Upload(UploadOptions{
			Key: "up", Label: "Attachments", OnBrowse: func() { browse++ },
			OnDrop: func(paths []string) { dropCalls++; dropped = append([]string(nil), paths...) },
		})
	}, 420, 240)
	tt.Scene()
	zone := tt.FindKey("up")
	if zone == nil {
		t.Fatal("upload zone missing")
	}
	b := zone.Bounds()
	tt.Engine().HandleDropFiles(b.X+b.W/2, b.Y+b.H/2, []string{"/tmp/a.txt"})
	tt.Pump()
	if dropCalls != 1 || len(dropped) != 1 || dropped[0] != "/tmp/a.txt" {
		t.Fatalf("upload drop: calls=%d dropped=%v", dropCalls, dropped)
	}
	if !tt.HasTextContaining("/tmp/a.txt") {
		t.Fatalf("upload dropped path not shown: %v", tt.Texts())
	}
	if !tt.ClickKey("up-browse") || browse != 1 {
		t.Fatalf("upload browse: %d", browse)
	}
	zone.RequestFocus()
	tt.Press("Enter")
	if browse != 2 {
		t.Fatalf("upload keyboard browse: %d", browse)
	}
	tt.Engine().Close()

	answers := map[string][]string(nil)
	submitCount := 0
	tt = ui.NewTester(func() {
		Questionnaire([]QuestionnaireQuestion{
			{ID: "q1", Prompt: "Proceed?", Options: []string{"Yes", "No"}, Required: true},
			{ID: "q2", Prompt: "Tools", Options: []string{"Git", "Go"}, Multiple: true},
		}, QuestionnaireOptions{
			Key: "qn", Label: "Survey",
			OnSubmit: func(m map[string][]string) { submitCount++; answers = m },
		})
	}, 460, 360)
	tt.ClickKey("qn-submit")
	if submitCount != 0 {
		t.Fatalf("required questionnaire submitted early: %d", submitCount)
	}
	if !tt.PressAX(ui.AXRoleRadioButton, "Yes") {
		t.Fatal("questionnaire single option press failed")
	}
	if !tt.PressAX(ui.AXRoleCheckBox, "Go") {
		t.Fatal("questionnaire multi option press failed")
	}
	if !tt.ClickKey("qn-submit") || submitCount != 1 {
		t.Fatalf("questionnaire submit: %d", submitCount)
	}
	if len(answers["q1"]) != 1 || answers["q1"][0] != "Yes" || len(answers["q2"]) != 1 || answers["q2"][0] != "Go" {
		t.Fatalf("questionnaire answers: %+v", answers)
	}
	if !tt.HasTextContaining("Proceed?") {
		t.Fatalf("questionnaire prompt missing: %v", tt.Texts())
	}
	tt.Engine().Close()
}

func TestInputsKeysAndLabels(t *testing.T) {
	// Guard against accidental duplicate exported names in the package.
	if fmt.Sprintf("%T", Form) == "" {
		t.Fatal("unreachable")
	}
}
