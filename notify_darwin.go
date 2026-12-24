//go:build darwin && !ios

package kite

import (
	"errors"
	"fmt"

	"github.com/amuluze/kite/internal/macos"
)

func wrapNotificationError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, macos.ErrNotificationUnavailable) {
		return fmt.Errorf("%w: %w", ErrNotificationsUnavailable, err)
	}
	return err
}

// Notify delivers a local user notification request. In unbundled binaries
// (go run / go test without a .app bundle identifier) it returns an error
// matching errors.Is(err, ErrNotificationsUnavailable) without triggering any
// system exception or showing a prompt. Delivery requires notification
// authorization (see RequestNotificationAuthorization).
func (a *App) Notify(opts NotifyOptions) error {
	if a == nil || a.app == nil {
		return errors.New("kite: app not initialized")
	}
	return wrapNotificationError(a.app.Notify(macos.NotifySpec{Title: opts.Title, Subtitle: opts.Subtitle, Body: opts.Body}))
}

// NotificationAuthorizationStatus queries UserNotifications authorization and
// delivers one NotificationAuthResult to the returned buffered channel. In
// unbundled binaries it returns an ErrNotificationsUnavailable error instead.
func (a *App) NotificationAuthorizationStatus() (<-chan NotificationAuthResult, error) {
	if a == nil || a.app == nil {
		return nil, errors.New("kite: app not initialized")
	}
	nch, err := a.app.NotificationAuthorizationStatus()
	if err != nil {
		return nil, wrapNotificationError(err)
	}
	return forwardAuthChannel(nch), nil
}

// RequestNotificationAuthorization asynchronously requests Alert+Sound local
// notification authorization (only meaningful in a bundled, signed .app).
// Returns ErrNotificationsUnavailable in unbundled environments without
// prompting the user.
func (a *App) RequestNotificationAuthorization() (<-chan NotificationAuthResult, error) {
	if a == nil || a.app == nil {
		return nil, errors.New("kite: app not initialized")
	}
	nch, err := a.app.RequestNotificationAuthorization()
	if err != nil {
		return nil, wrapNotificationError(err)
	}
	return forwardAuthChannel(nch), nil
}

func forwardAuthChannel(nch <-chan macos.NotificationAuthOutcome) <-chan NotificationAuthResult {
	out := make(chan NotificationAuthResult, 1)
	go func() {
		defer close(out)
		for r := range nch {
			out <- NotificationAuthResult{Status: NotificationAuthStatus(r.Status), Err: r.Err}
		}
	}()
	return out
}
