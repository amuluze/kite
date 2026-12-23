package kite

// FileDialogOptions configures native open and save file dialogs.
// Extensions are file extensions with or without a leading dot (for example
// "png" or ".md"); an empty slice disables file-type filtering. Directory, when
// non-empty, is the initial directory path.
type FileDialogOptions struct {
	Title      string
	Message    string
	Prompt     string
	Directory  string
	FileName   string   // default/initial file name in the panel's name field
	Extensions []string // allowed file extensions, e.g. []string{"png", ".md"}

	// AllowMultiple lets OpenFile return multiple selected paths.
	AllowMultiple bool
	// AllowDirectories lets OpenFile choose directories (and files).
	AllowDirectories bool
	// CanCreateDirectories lets SaveFile create new folders in the panel.
	CanCreateDirectories bool
}
