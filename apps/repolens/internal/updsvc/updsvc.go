// Package updsvc wraps github.com/amuluze/kite/update into RepoLens's settings and
// menu update service, including the unconfigured product state where an
// Appcast URL or Ed25519 public key has not been supplied.
package updsvc

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/amuluze/kite/update"
)

const defaultUnavailableReason = "未配置 Appcast 地址或 Ed25519 公钥"

var errServiceUnavailable = errors.New("updsvc: 未配置更新源，无法执行更新操作")

// Config configures the RepoLens update service. An empty AppcastURL or
// PublicKeyHex (after trimming whitespace) selects the normal unconfigured
// product state rather than failing construction.
type Config struct {
	AppcastURL, PublicKeyHex, CurrentVersion, BundleID, CacheDir string
	RequestTimeout                                               time.Duration
}

// Service wraps a verified-source Updater and its UI-bindable UpdaterModel.
// Service values are safe to pass between UI callbacks; underlying Updater and
// UpdaterModel enforce their own synchronization.
type Service struct {
	updater   *update.Updater
	model     *update.UpdaterModel
	available bool
	reason    string
}

// New constructs a Service from cfg.
//
// When either AppcastURL or PublicKeyHex is empty after strings.TrimSpace, New
// returns a non-nil Service in the unconfigured state (Available() == false,
// error == nil). When both are non-empty, PublicKeyHex must be 64 hex digits
// encoding a 32-byte Ed25519 public key and AppcastURL must satisfy
// update.New (HTTPS); configuration errors return nil and a non-nil error.
func New(cfg Config) (*Service, error) {
	appcastURL := strings.TrimSpace(cfg.AppcastURL)
	pubHex := strings.TrimSpace(cfg.PublicKeyHex)
	if appcastURL == "" || pubHex == "" {
		return &Service{available: false, reason: defaultUnavailableReason}, nil
	}
	rawPub, err := hex.DecodeString(pubHex)
	if err != nil {
		return nil, fmt.Errorf("updsvc: PublicKeyHex 不是有效的十六进制字符串: %w", err)
	}
	if len(rawPub) != ed25519.PublicKeySize || len(pubHex) != 64 {
		return nil, fmt.Errorf("updsvc: PublicKeyHex 需为 %d 位 hex（%d 字节 Ed25519 公钥），实际解码 %d 字节", ed25519.PublicKeySize*2, ed25519.PublicKeySize, len(rawPub))
	}
	u, err := update.New(update.Config{
		PublicKey:      ed25519.PublicKey(rawPub),
		AppcastURL:     appcastURL,
		CurrentVersion: strings.TrimSpace(cfg.CurrentVersion),
		BundleID:       strings.TrimSpace(cfg.BundleID),
		CacheDir:       cfg.CacheDir,
		RequestTimeout: cfg.RequestTimeout,
	})
	if err != nil {
		return nil, fmt.Errorf("updsvc: 构造 Updater 失败: %w", err)
	}
	m, err := update.NewUpdaterModel(u)
	if err != nil {
		return nil, fmt.Errorf("updsvc: 构造 UpdaterModel 失败: %w", err)
	}
	return &Service{updater: u, model: m, available: true}, nil
}

// Available reports whether an Appcast URL and valid public key are configured.
func (s *Service) Available() bool {
	return s != nil && s.available && s.updater != nil
}

// UnavailableReason returns a human-readable Chinese reason when the service is
// unavailable, or "" when Available() is true.
func (s *Service) UnavailableReason() string {
	if s == nil {
		return "更新服务未初始化"
	}
	if s.Available() {
		return ""
	}
	if s.reason != "" {
		return s.reason
	}
	return defaultUnavailableReason
}

// Updater returns the underlying *update.Updater, or nil when unavailable.
func (s *Service) Updater() *update.Updater {
	if s == nil {
		return nil
	}
	return s.updater
}

// Model returns the *update.UpdaterModel for UI signal binding, or nil when
// unavailable. Model signals update on the UI thread via ui.Post.
func (s *Service) Model() *update.UpdaterModel {
	if s == nil {
		return nil
	}
	return s.model
}

// StartCheck starts Model().StartCheck(ctx) in the background. It returns false
// without side effects when the service is unavailable.
func (s *Service) StartCheck(ctx context.Context) bool {
	if !s.Available() || s.model == nil {
		return false
	}
	s.model.StartCheck(ctx)
	return true
}

// StartDownload starts Model().StartDownload(ctx) in the background after a
// successful StartCheck. It returns false when the service is unavailable.
func (s *Service) StartDownload(ctx context.Context) bool {
	if !s.Available() || s.model == nil {
		return false
	}
	s.model.StartDownload(ctx)
	return true
}

// Cancel cancels any in-flight model check or download. It is safe on nil or
// unconfigured services and on nil context handling.
func (s *Service) Cancel() {
	if s != nil && s.model != nil {
		s.model.Cancel()
	}
}

// Check synchronously fetches and verifies the appcast via Updater.Check.
func (s *Service) Check(ctx context.Context) (update.Release, error) {
	if !s.Available() {
		return update.Release{}, errServiceUnavailable
	}
	if ctx == nil {
		ctx = context.Background()
	}
	return s.updater.Check(ctx)
}

// Download synchronously downloads, hashes, extracts and verifies the release
// via Updater.Download. progress, when non-nil, receives fractions in [0, 1].
func (s *Service) Download(ctx context.Context, rel update.Release, progress func(float64)) error {
	if !s.Available() {
		return errServiceUnavailable
	}
	if ctx == nil {
		ctx = context.Background()
	}
	return s.updater.Download(ctx, rel, progress)
}

// StagedAppPath returns the extracted, verified .app bundle directory path from
// the latest successful Download. The path reported by u.DownloadedRelease()
// is already the single extracted ".app" bundle directory (not its parent
// staging directory), verified by findSingleAppBundle in download.go.
func (s *Service) StagedAppPath() (string, bool) {
	if !s.Available() {
		return "", false
	}
	_, appPath, ok := s.updater.DownloadedRelease()
	if !ok || appPath == "" {
		return "", false
	}
	return appPath, true
}

// InstallAndRelaunch launches the detached updater helper to swap the verified
// staged bundle after this process exits. On success the caller must exit its
// own process promptly (and the GUI app should quit normally).
func (s *Service) InstallAndRelaunch() error {
	if !s.Available() {
		return errServiceUnavailable
	}
	return s.updater.InstallAndRelaunch()
}

// StatusText maps an update.State and optional available version into concise
// Chinese status copy for UI labels and menus.
func StatusText(st update.State, version string) string {
	switch st {
	case update.StateIdle:
		return "尚未检查更新"
	case update.StateChecking:
		return "正在检查更新…"
	case update.StateAvailable:
		if v := strings.TrimSpace(version); v != "" {
			return "发现新版本 " + v
		}
		return "发现新版本"
	case update.StateDownloading:
		return "正在下载更新…"
	case update.StateVerifying:
		return "正在校验更新包…"
	case update.StateReady:
		return "更新已就绪，重启后生效"
	case update.StateError:
		return "更新检查或下载失败"
	default:
		return "未知状态"
	}
}

// CanCheck reports whether a check action can be started from st.
// Unconfigured services must additionally be gated by Service.Available().
func CanCheck(st update.State) bool {
	switch st {
	case update.StateIdle, update.StateAvailable, update.StateError:
		return true
	default:
		return false
	}
}

// CanDownload reports whether a download can be started from st (Available only).
func CanDownload(st update.State) bool {
	return st == update.StateAvailable
}

// CanInstall reports whether install-and-relaunch can be triggered from st
// (Ready only).
func CanInstall(st update.State) bool {
	return st == update.StateReady
}

// ProgressPercent converts a fractional progress value in [0, 1] to an integer
// percentage in [0, 100], rounding to the nearest integer (四舍五入) and
// clamping out-of-range values. NaN and values <= 0 map to 0; values >= 1 map to 100.
func ProgressPercent(p float64) int {
	if math.IsNaN(p) || p <= 0 {
		return 0
	}
	if p >= 1 {
		return 100
	}
	return int(p*100 + 0.5)
}
