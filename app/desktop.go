package app

import (
	"errors"
	"sync"
)

var errStatusItemClosed = errors.New("kite: status item is closed or unavailable")

// NotifyOptions describes a local user notification. Sending requires a
// bundled, signed `.app` environment with UserNotifications authorization.
type NotifyOptions struct {
	Title    string
	Subtitle string
	Body     string
}

// NotificationAuthStatus mirrors UNAuthorizationStatus values.
type NotificationAuthStatus int

const (
	// NotificationAuthNotDetermined means the user has not responded to an authorization prompt yet.
	NotificationAuthNotDetermined NotificationAuthStatus = iota
	// NotificationAuthDenied means the user denied notification permission.
	NotificationAuthDenied
	// NotificationAuthAuthorized means notifications are authorized.
	NotificationAuthAuthorized
	// NotificationAuthProvisional means quiet/provisional delivery is authorized.
	NotificationAuthProvisional
)

// String returns a human-readable authorization status name.
func (s NotificationAuthStatus) String() string {
	switch s {
	case NotificationAuthNotDetermined:
		return "notDetermined"
	case NotificationAuthDenied:
		return "denied"
	case NotificationAuthAuthorized:
		return "authorized"
	case NotificationAuthProvisional:
		return "provisional"
	default:
		return "unknown"
	}
}

// NotificationAuthResult is delivered on the channel returned by
// NotificationAuthorizationStatus or RequestNotificationAuthorization.
type NotificationAuthResult struct {
	Status NotificationAuthStatus
	Err    error
}

// ErrNotificationsUnavailable is returned when local notifications cannot be
// used in the current binary environment (not a .app bundle with a bundle
// identifier, missing UserNotifications framework or no current notification
// center). Callers can match it with errors.Is.
var ErrNotificationsUnavailable = errors.New("kite: local notifications require a bundled .app environment with a bundle identifier and UserNotifications framework")

// StatusItemOptions configures a macOS menu-bar status item (NSStatusItem).
// Clicking the status item opens its attached native menu (Menus). SymbolName,
// when non-empty, sets an SF Symbol template-style image on the status button;
// otherwise Title text is shown. Tooltip is shown on hover.
type StatusItemOptions struct {
	Title      string
	Tooltip    string
	SymbolName string
	Menus      []Menu
}

// StatusItem is a menu-bar status item handle. Close is idempotent and cleans
// up its native NSMenu callback tags and NSStatusItem registration.
type StatusItem struct {
	closeOnce  sync.Once
	closeFn    func()
	setTitleFn func(string)
	setMenuFn  func(...Menu) error
}

// SetTitle updates the status item's text title. Safe on nil or closed handles.
func (s *StatusItem) SetTitle(title string) {
	if s == nil || s.setTitleFn == nil {
		return
	}
	s.setTitleFn(title)
}

// SetMenu replaces the status item's native dropdown menu in place (no need to
// recreate the NSStatusItem). Returns an error on nil or closed status item.
func (s *StatusItem) SetMenu(menus ...Menu) error {
	if s == nil || s.setMenuFn == nil {
		return errStatusItemClosed
	}
	return s.setMenuFn(menus...)
}

// Close removes the status item from the menu bar and releases its resources.
// Safe to call multiple times or on nil receivers.
func (s *StatusItem) Close() {
	if s == nil {
		return
	}
	s.closeOnce.Do(func() {
		if s.closeFn != nil {
			s.closeFn()
		}
	})
}
