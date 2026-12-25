//go:build darwin && !ios

package macos

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// ErrNotificationUnavailable is the native sentinel for unavailable local
// notification environments (unbundled binaries, missing framework/center).
var ErrNotificationUnavailable = errors.New("macos: user notifications unavailable in this environment")

// NotificationBundleSupportError is a pure guard checking whether the binary
// bundle environment and framework symbols satisfy UserNotifications preconditions.
// Returns ErrNotificationUnavailable-wrapped error (never panics, never touches
// UNUserNotificationCenter).
func NotificationBundleSupportError(bundleID, bundlePath string, fwLoaded, classFound bool) error {
	if strings.TrimSpace(bundleID) == "" {
		return fmt.Errorf("%w: main bundle has no bundle identifier (run inside a bundled .app)", ErrNotificationUnavailable)
	}
	if !strings.HasSuffix(bundlePath, ".app") {
		return fmt.Errorf("%w: main bundle path %q is not a .app bundle", ErrNotificationUnavailable, bundlePath)
	}
	if !fwLoaded || !classFound {
		return fmt.Errorf("%w: UserNotifications.framework or UNUserNotificationCenter unavailable", ErrNotificationUnavailable)
	}
	return nil
}

// NotifySpec holds content for a local notification request.
type NotifySpec struct {
	Title    string
	Subtitle string
	Body     string
}

// NotificationAuthOutcome is the async result of an authorization status check
// or authorization request.
type NotificationAuthOutcome struct {
	Status int // UNAuthorizationStatus raw int (0 NotDetermined, 1 Denied, 2 Authorized, 3 Provisional)
	Err    error
}

var (
	notifyOnce    sync.Once
	notifyOnceErr error
	unCenterClass id
	notifyMsgObj  func(o id, s objc.SEL, a id) id
)

func checkNotificationsEnvironment() error {
	// Pure bundle checks run BEFORE touching UNUserNotificationCenter at all,
	// because +currentNotificationCenter throws NSInternalInconsistencyException
	// in unbundled go run / go test executables.
	bundle := send(class("NSBundle"), "mainBundle")
	if bundle == 0 {
		return fmt.Errorf("%w: NSBundle.mainBundle is nil", ErrNotificationUnavailable)
	}
	bundleID := goString(send(bundle, "bundleIdentifier"))
	bundlePath := goString(send(bundle, "bundlePath"))
	// First quick check with framework not yet touched so non-bundled binaries
	// short-circuit without even dlopening UserNotifications.
	if err := NotificationBundleSupportError(bundleID, bundlePath, true, true); err != nil {
		return err
	}
	notifyOnce.Do(func() {
		load()
		libUN, err := purego.Dlopen("/System/Library/Frameworks/UserNotifications.framework/UserNotifications", purego.RTLD_LAZY)
		_ = libUN // dlopen handle stays open for process lifetime by design
		if err != nil {
			notifyOnceErr = fmt.Errorf("%w: cannot load UserNotifications.framework: %v", ErrNotificationUnavailable, err)
			return
		}
		unCenterClass = id(objc.GetClass("UNUserNotificationCenter"))
		purego.RegisterFunc(&notifyMsgObj, msgSendAddr)
		if unCenterClass == 0 {
			notifyOnceErr = fmt.Errorf("%w: UNUserNotificationCenter class missing", ErrNotificationUnavailable)
		}
	})
	if notifyOnceErr != nil {
		return notifyOnceErr
	}
	if err := NotificationBundleSupportError(bundleID, bundlePath, true, unCenterClass != 0); err != nil {
		return err
	}
	return nil
}

func currentUNCenter() (id, error) {
	if err := checkNotificationsEnvironment(); err != nil {
		return 0, err
	}
	center := send(unCenterClass, "currentNotificationCenter")
	if center == 0 {
		return 0, fmt.Errorf("%w: currentNotificationCenter returned nil", ErrNotificationUnavailable)
	}
	return center, nil
}

// Notify enqueues a local notification request (UNMutableNotificationContent)
// after verifying a bundled environment. It never panics on unbundled binaries.
func (a *App) Notify(spec NotifySpec) error {
	center, err := currentUNCenter()
	if err != nil {
		return err
	}
	content := alloc("UNMutableNotificationContent")
	defer release(content)
	if spec.Title != "" {
		s := nsString(spec.Title)
		send(content, "setTitle:", uintptr(s))
		release(s)
	}
	if spec.Subtitle != "" {
		s := nsString(spec.Subtitle)
		send(content, "setSubtitle:", uintptr(s))
		release(s)
	}
	if spec.Body != "" {
		s := nsString(spec.Body)
		send(content, "setBody:", uintptr(s))
		release(s)
	}
	ident := nsString(newNotificationRequestIdentifier())
	defer release(ident)
	req := send(class("UNNotificationRequest"), "requestWithIdentifier:content:trigger:", uintptr(ident), uintptr(content), 0)
	if req == 0 {
		return errors.New("kite: UNNotificationRequest creation failed")
	}
	blk := objc.NewBlock(func(_ objc.Block, errObj id) {
		// Delivery errors cannot be surfaced through the synchronous Notify call
		// after enqueueing; intentionally ignored without logging user data.
		_ = errObj
	})
	send(center, "addNotificationRequest:withCompletionHandler:", uintptr(req), uintptr(blk))
	blk.Release()
	return nil
}

var notifyIDFallback atomic.Uint64

// newNotificationRequestIdentifier returns a fresh random hex identifier so
// each local notification enqueues separately instead of replacing a shared id.
func newNotificationRequestIdentifier() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err == nil {
		return hex.EncodeToString(b[:])
	}
	return fmt.Sprintf("%x-%x", uint64(time.Now().UnixNano()), notifyIDFallback.Add(1))
}

// NotificationAuthorizationStatus asynchronously queries UNUserNotificationCenter
// settings and delivers one NotificationAuthOutcome to a buffered channel.
func (a *App) NotificationAuthorizationStatus() (<-chan NotificationAuthOutcome, error) {
	center, err := currentUNCenter()
	if err != nil {
		return nil, err
	}
	ch := make(chan NotificationAuthOutcome, 1)
	blk := objc.NewBlock(func(_ objc.Block, settings id) {
		st := 0
		if settings != 0 {
			st = sendInt(settings, "authorizationStatus")
		}
		ch <- NotificationAuthOutcome{Status: st}
		close(ch)
	})
	send(center, "getNotificationSettingsWithCompletionHandler:", uintptr(blk))
	blk.Release()
	return ch, nil
}

// RequestNotificationAuthorization asynchronously requests Alert+Sound
// authorization and delivers the resulting outcome to a buffered channel.
func (a *App) RequestNotificationAuthorization() (<-chan NotificationAuthOutcome, error) {
	center, err := currentUNCenter()
	if err != nil {
		return nil, err
	}
	ch := make(chan NotificationAuthOutcome, 1)
	// UNAuthorizationOptionSound = 1<<1 (2) | UNAuthorizationOptionAlert = 1<<2 (4) => 6.
	blk := objc.NewBlock(func(_ objc.Block, granted bool, errObj id) {
		res := NotificationAuthOutcome{Status: 1} // Denied
		if granted {
			res.Status = 2 // Authorized
		}
		if errObj != 0 {
			res.Err = errors.New(goString(send(errObj, "localizedDescription")))
		}
		ch <- res
		close(ch)
	})
	send(center, "requestAuthorizationWithOptions:completionHandler:", uintptr(6), uintptr(blk))
	blk.Release()
	return ch, nil
}
