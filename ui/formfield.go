package ui

type formFieldState struct {
	helpSig, errSig *Signal[string]
	helpGen, errGen uint64
	control         *Node
	origHint        string
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// FormField lays out a caption-sized label above control, followed by optional
// help and validation error rows configured with FieldHelp and FieldError.
// The container defaults to a SpaceXS gap and a SpaceLG bottom margin, both
// following SetTheme metric changes unless explicitly overridden.
func FormField(label string, control *Node) *Node {
	n := Column()
	th := n.resolvedTheme()
	roles := &n.ensureInter().roles
	roles.gapSpaceXS = true
	roles.marginBottomLG = true
	n.st.Gap = th.Metrics.SpaceXS
	n.st.MarginBottom = th.Metrics.SpaceLG

	st := &formFieldState{
		helpSig: NewSignal(""),
		errSig:  NewSignal(""),
		control: control,
	}
	if control != nil {
		st.origHint = control.ensureInter().axHint
	}
	n.ensureInter().widgetState = st

	// Detach a pre-built control from the outer builder's parent before placing
	// it between the label and the help/error rows.
	if control != nil {
		if control.parent != nil {
			control.parent.children = removeChildNode(control.parent.children, control)
		}
		if p := n.parent; p != nil {
			p.children = removeChildNode(p.children, control)
		}
		control.parent = n
		control.detached = false
	}

	n.Children(func() {
		lbl := Text(label)
		lbl.ensureInter().roles.fontRole = 1
		lbl.st.FontSize = n.resolvedTheme().Metrics.FontSizeCaption
		lbl.Foreground(ThemeMuted)

		if control != nil {
			n.children = append(n.children, control)
		}

		Show(func() bool { return st.helpSig.Get() != "" }, func() {
			help := Text(func() string { return st.helpSig.Get() })
			help.ensureInter().roles.fontRole = 1
			help.st.FontSize = n.resolvedTheme().Metrics.FontSizeCaption
			help.Foreground(ThemeMuted)
		})

		Show(func() bool { return st.errSig.Get() != "" }, func() {
			row := Row().Align(AlignCenter).Gap(4)
			row.Children(func() {
				curTh := n.resolvedTheme()
				mark := Text("!")
				mark.ensureInter().roles.fontRole = 1
				mark.st.FontSize = curTh.Metrics.FontSizeCaption
				mark.st.FontWeight = WeightBold
				mark.st.Foreground = curTh.Error
				mark.Foreground(ThemeError)

				msg := Text(func() string { return st.errSig.Get() })
				msg.ensureInter().roles.fontRole = 1
				msg.ensureInter().roles.errorFg = true
				msg.st.FontSize = curTh.Metrics.FontSizeCaption
				msg.st.Foreground = curTh.Error
			})
		})
	})

	NewEffect(func() {
		msg := st.errSig.Get()
		if control == nil {
			return
		}
		inter := control.ensureInter()
		if msg != "" {
			inter.axHint = msg
		} else {
			inter.axHint = st.origHint
		}
		if control.engine != nil {
			control.markNodeChanged()
		}
	})

	return n
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// FieldHelp sets the help text of a FormField (a string, func() string,
// *Signal[string] or *Memo[string]). An empty string hides the help row. Later
// calls replace earlier bindings. It is a no-op on non-FormField nodes.
func (n *Node) FieldHelp(help any) *Node {
	if n == nil || n.inter == nil {
		return n
	}
	st, ok := n.inter.widgetState.(*formFieldState)
	if !ok || st == nil {
		return n
	}
	st.helpGen++
	gen := st.helpGen
	prevOwner := currentOwner
	currentOwner = n.owner
	defer func() { currentOwner = prevOwner }()
	bindAny[string](help, func(s string) {
		if st.helpGen == gen {
			done := derivedWriteScope()
			defer done()
			st.helpSig.Set(s)
		}
	})
	return n
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// FieldError sets the validation error of a FormField (a string, func() string,
// *Signal[string] or *Memo[string]). Non-empty text shows an error-colored "!"
// marker plus the message and sets the control's accessibility hint. Later
// calls replace earlier bindings. It is a no-op on non-FormField nodes.
func (n *Node) FieldError(err any) *Node {
	if n == nil || n.inter == nil {
		return n
	}
	st, ok := n.inter.widgetState.(*formFieldState)
	if !ok || st == nil {
		return n
	}
	st.errGen++
	gen := st.errGen
	prevOwner := currentOwner
	currentOwner = n.owner
	defer func() { currentOwner = prevOwner }()
	bindAny[string](err, func(s string) {
		if st.errGen == gen {
			done := derivedWriteScope()
			defer done()
			st.errSig.Set(s)
		}
	})
	return n
}

// Experimental: not covered by the 1.0 frozen API contract.
//
// Title creates a bold page title text using Metrics.FontSizeTitle by default.
// Its font size follows SetTheme metric changes unless an explicit FontSize is
// applied, and its value accepts any StringValue (string, function, Signal, Memo).
func Title[V StringValue](v V) *Node {
	t := Text(v)
	th := t.resolvedTheme()
	t.ensureInter().roles.fontRole = 2
	t.st.FontSize = th.Metrics.FontSizeTitle
	t.st.FontWeight = WeightBold
	return t
}
