package ui

// Experimental: not covered by the 1.0 frozen API contract.
//
// Remake describes one successful rebuild of a dynamic branch (Show, Dynamic,
// or DynamicOn). Kind is "Show", "Dynamic" or "DynamicOn"; Initial reports
// whether this was the container's first build; Nodes is the number of top-level
// child nodes produced by the branch. Branch builds that panic and roll back
// are not recorded.
type Remake struct {
	Kind    string // "Show", "Dynamic", or "DynamicOn"
	Initial bool   // true on the container's initial build
	Nodes   int    // top-level nodes built by this branch
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// Remakes returns a copy of the branch rebuild records captured so far by a
// Tester created with NewTester, in capture order. Modifying or appending to the
// returned slice never affects later calls. A nil *Tester returns nil.
func (t *Tester) Remakes() []Remake {
	if t == nil || t.e == nil {
		return nil
	}
	recs := t.e.remakes
	out := make([]Remake, len(recs))
	for i, r := range recs {
		out[i] = Remake{Kind: r.kind, Initial: r.initial, Nodes: r.nodes}
	}
	return out
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// ViewRuns reports how many times the engine executed the top-level view
// function. One-time views run once, so assertions can check that interactions
// never re-run the view; retries after a failed initial build may exceed 1.
// A nil *Tester returns 0.
func (t *Tester) ViewRuns() int {
	if t == nil || t.e == nil {
		return 0
	}
	return t.e.viewRuns
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// Untracked returns a fresh copy of the untracked Peek diagnostics recorded on
// this Tester engine: reads of Signal.Peek or Memo.Peek inside a reactive
// computation without untracked(...). Each string includes the caller file and
// line. Mutating or appending to the result does not affect later calls.
func (t *Tester) Untracked() []string {
	if t == nil || t.e == nil || t.e.diag == nil {
		return nil
	}
	return copyStrings(t.e.diag.untracked)
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// OwnedWrites returns a fresh copy of the signal-write diagnostics recorded on
// this Tester engine: Signal.Set calls made inside a view builder or a reactive
// computation/Effect. Mutating or appending to the result does not affect later
// calls.
func (t *Tester) OwnedWrites() []string {
	if t == nil || t.e == nil || t.e.diag == nil {
		return nil
	}
	return copyStrings(t.e.diag.ownedWrites)
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// StaticEffects returns a fresh copy of the static-Effect diagnostics recorded
// on this Tester engine: NewEffect bodies whose initial run completed with zero
// reactive dependencies. Mutating or appending to the result does not affect
// later calls.
func (t *Tester) StaticEffects() []string {
	if t == nil || t.e == nil || t.e.diag == nil {
		return nil
	}
	return copyStrings(t.e.diag.staticEffect)
}

func copyStrings(src []string) []string {
	out := make([]string, len(src))
	copy(out, src)
	return out
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// FindAX returns the accessibility nodes in the current snapshot (which
// triggers layout) matching role and label: an empty role matches any role, an
// empty label matches any label, and non-empty values require exact equality.
// Snapshot order is preserved. It returns a non-nil empty slice when nothing
// matches; the returned slice is always independent of internal storage.
func (t *Tester) FindAX(role AXRole, label string) []AXNode {
	out := make([]AXNode, 0)
	if t == nil || t.e == nil {
		return out
	}
	for _, n := range t.e.AccessibilitySnapshot() {
		if role != "" && n.Role != role {
			continue
		}
		if label != "" && n.Label != label {
			continue
		}
		out = append(out, n)
	}
	return out
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// PressAX finds the first accessibility node matching role and label using
// FindAX and performs its "press" accessibility action, returning whether the
// action succeeded. It returns false when no node matches or the target is no
// longer actionable (for example after being detached).
func (t *Tester) PressAX(role AXRole, label string) bool {
	if t == nil || t.e == nil {
		return false
	}
	match := t.FindAX(role, label)
	if len(match) == 0 {
		return false
	}
	return t.e.AccessibilityNodeAction(match[0].Target(), "press")
}
