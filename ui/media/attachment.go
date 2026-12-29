package media

import (
	"fmt"

	"github.com/amuluze/kite/ui"
)

// AttachmentStatus describes the lifecycle state shown by an
// Attachment card.
type AttachmentStatus int

const (
	// AttachmentPending is a queued attachment.
	AttachmentPending AttachmentStatus = iota
	// AttachmentUploading is an attachment upload in progress.
	AttachmentUploading
	// AttachmentSuccess is a successfully uploaded attachment.
	AttachmentSuccess
	// AttachmentWarning is an attachment with a warning.
	AttachmentWarning
	// AttachmentError is a failed attachment.
	AttachmentError
)

// AttachmentOptions configures an Attachment card.
type AttachmentOptions struct {
	// Name is the file name shown in the card and used in the accessible label.
	Name string
	// Size is the file size in bytes, formatted for display.
	Size int64
	// Status controls the status text and its semantic theme color.
	Status AttachmentStatus
	// Image, when non-nil, is drawn as a square cover thumbnail.
	Image *ui.Image
	// OnClick makes the card actionable and keyboard focusable when non-nil.
	OnClick func()
	// Disabled disables clicks, keyboard activation and accessibility actions.
	Disabled bool
	// Label overrides the accessible label.
	Label string
	// Key assigns a stable lookup key to the root node.
	Key string
}

func attachmentStatusInfo(status AttachmentStatus) (label string, token ui.ThemeColor) {
	switch status {
	case AttachmentPending:
		return "Pending", ui.ThemeMuted
	case AttachmentUploading:
		return "Uploading", ui.ThemeAccent
	case AttachmentSuccess:
		return "Uploaded", ui.ThemeSuccess
	case AttachmentWarning:
		return "Warning", ui.ThemeWarning
	case AttachmentError:
		return "Failed", ui.ThemeError
	default:
		return "Pending", ui.ThemeMuted
	}
}

// Attachment returns a file or image attachment card showing a
// name, formatted byte size and a status line mapped to semantic theme tokens
// (ThemeMuted/ThemeAccent, ThemeSuccess, ThemeWarning, ThemeError). When
// OnClick is set the card is a focusable AXButton activated by click, Enter,
// Space or AX press; Disabled blocks all activation and is reflected in AX.
func Attachment(opts AttachmentOptions) *ui.Node {
	m := ui.DefaultTheme.Metrics
	name := opts.Name
	if name == "" {
		name = "Attachment"
	}
	sizeText := formatBytes(opts.Size)
	statusLabel, statusToken := attachmentStatusInfo(opts.Status)

	label := opts.Label
	if label == "" {
		label = fmt.Sprintf("%s, %s, %s", name, sizeText, statusLabel)
	}
	role := ui.AXRoleGroup
	if opts.OnClick != nil {
		role = ui.AXRoleButton
	}
	root := ui.Row().FillWidth().Align(ui.AlignCenter).Gap(m.SpaceSM).
		Pad(m.SpaceSM).
		Background(ui.ThemeSurface).
		Border(1, ui.ThemeBorder).
		Radius(m.RadiusLarge).
		Role(role).AccessibilityLabel(label).
		Disabled(opts.Disabled)
	withKey(root, opts.Key)
	if opts.OnClick != nil {
		root.Focusable(!opts.Disabled)
		root.OnClick(func() {
			if opts.Disabled {
				return
			}
			opts.OnClick()
		})
		root.OnKey(func(ev ui.KeyEvent) bool {
			if opts.Disabled {
				return false
			}
			if ev.Key == "Enter" || ev.Text == " " {
				opts.OnClick()
				return true
			}
			return false
		})
		root.Style(
			ui.StyleWhen(ui.Hovered(), ui.Background(ui.ThemeHover)),
			ui.StyleWhen(ui.Focused(), ui.Border(2, ui.ThemeFocus)),
		)
	}
	root.Children(func() {
		if opts.Image != nil {
			ui.ImageView(opts.Image).
				Width(m.ControlHeight).Height(m.ControlHeight).
				Fit(ui.FitCover).Radius(m.RadiusSmall)
		}
		info := ui.Column().Grow().Gap(m.SpaceXS).Align(ui.AlignStart)
		info.Children(func() {
			ui.Text(name).Bold().Foreground(ui.ThemeText)
			row := ui.Row().Align(ui.AlignCenter).Gap(m.SpaceSM)
			row.Children(func() {
				ui.Text(sizeText).
					FontSize(m.FontSizeCaption).
					Foreground(ui.ThemeMuted)
				ui.Text(statusLabel).
					Bold().
					FontSize(m.FontSizeCaption).
					Foreground(statusToken)
			})
		})
	})
	return root
}
