package feedback

import "github.com/amuluze/kite/ui"

// Kind selects the semantic tone used by feedback components.
type Kind uint8

const (
	// KindInfo uses the ThemeAccent semantic token.
	KindInfo Kind = iota
	// KindSuccess uses the ThemeSuccess semantic token.
	KindSuccess
	// KindWarning uses the ThemeWarning semantic token.
	KindWarning
	// KindError uses the ThemeError semantic token.
	KindError
)

func normalizeKind(k Kind) Kind {
	switch k {
	case KindInfo, KindSuccess, KindWarning, KindError:
		return k
	}
	return KindInfo
}

func kindToken(k Kind) ui.ThemeColor {
	switch normalizeKind(k) {
	case KindSuccess:
		return ui.ThemeSuccess
	case KindWarning:
		return ui.ThemeWarning
	case KindError:
		return ui.ThemeError
	default:
		return ui.ThemeAccent
	}
}

func kindLabel(k Kind) string {
	switch normalizeKind(k) {
	case KindSuccess:
		return "Success"
	case KindWarning:
		return "Warning"
	case KindError:
		return "Error"
	default:
		return "Info"
	}
}

func feedbackMetrics() ui.ThemeMetrics {
	return ui.DefaultTheme.Metrics
}

func actionButton(label string, onAction func()) *ui.Node {
	if label == "" || onAction == nil {
		return nil
	}
	return ui.PrimaryButton(label).OnClick(onAction)
}
