package ui

func isCaretNavigationKey(key string) bool {
	switch key {
	case "Left", "Right", "Up", "Down", "Home", "End":
		return true
	default:
		return false
	}
}
