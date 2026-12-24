package kite

import (
	"errors"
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
