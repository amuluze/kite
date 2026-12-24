package update

import (
	"context"
	"errors"
	"sync"

	"github.com/amuluze/kite/ui"
)

// State enumerates UpdaterModel lifecycle states (no UI chrome imposed).
type State string

const (
	StateIdle        State = "Idle"
	StateChecking    State = "Checking"
	StateAvailable   State = "Available"
	StateDownloading State = "Downloading"
	StateVerifying   State = "Verifying"
	StateReady       State = "Ready"
	StateError       State = "Error"
)

// String returns the human-readable state name.
func (s State) String() string { return string(s) }

// UpdaterModel wraps an Updater with UI Signal fields for optional application
// UI. State updates from background goroutines are always marshaled onto the
// UI thread via ui.Post (never calling Signal.Set from worker goroutines).
type UpdaterModel struct {
	State        *ui.Signal[State]
	Progress     *ui.Signal[float64]
	Version      *ui.Signal[string]
	ErrorMessage *ui.Signal[string]

	updater *Updater
	mu      sync.Mutex
	rel     Release
	hasRel  bool
	gen     uint64
	cancel  context.CancelFunc
}

// NewUpdaterModel constructs an UpdaterModel for a non-nil Updater.
func NewUpdaterModel(u *Updater) (*UpdaterModel, error) {
	if u == nil {
		return nil, errors.New("update: nil Updater")
	}
	return &UpdaterModel{
		State:        ui.NewSignal(StateIdle),
		Progress:     ui.NewSignal(0.0),
		Version:      ui.NewSignal(""),
		ErrorMessage: ui.NewSignal(""),
		updater:      u,
	}, nil
}

// CurrentRelease returns the latest available release found by StartCheck.
func (m *UpdaterModel) CurrentRelease() (Release, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.rel, m.hasRel
}

// StartCheck runs Updater.Check in a background goroutine. On completion UI
// signals move to Available (or Idle for ErrUpToDate, Error for real errors).
func (m *UpdaterModel) StartCheck(parent context.Context) {
	if parent == nil {
		parent = context.Background()
	}
	m.mu.Lock()
	if m.cancel != nil {
		m.cancel()
	}
	ctx, cancel := context.WithCancel(parent)
	m.cancel = cancel
	m.gen++
	gen := m.gen
	m.mu.Unlock()

	m.State.Set(StateChecking)
	m.ErrorMessage.Set("")

	go func() {
		rel, err := m.updater.Check(ctx)
		ui.Post(func() {
			m.mu.Lock()
			current := m.gen == gen
			m.mu.Unlock()
			if !current {
				return
			}
			if err != nil {
				if errors.Is(err, ErrUpToDate) {
					m.State.Set(StateIdle)
					return
				}
				if errors.Is(err, context.Canceled) && ctx.Err() != nil {
					m.State.Set(StateIdle)
					return
				}
				m.ErrorMessage.Set(err.Error())
				m.State.Set(StateError)
				return
			}
			m.mu.Lock()
			m.rel = rel
			m.hasRel = true
			m.mu.Unlock()
			m.Version.Set(rel.Version)
			m.State.Set(StateAvailable)
		})
	}()
}

// StartDownload downloads the release found by StartCheck in a background
// goroutine, updating Progress during download and moving to Ready when the
// verified bundle is ready to install.
func (m *UpdaterModel) StartDownload(parent context.Context) {
	m.mu.Lock()
	if !m.hasRel {
		m.mu.Unlock()
		m.ErrorMessage.Set("update: no available release to download; run StartCheck first")
		m.State.Set(StateError)
		return
	}
	rel := m.rel
	if m.cancel != nil {
		m.cancel()
	}
	ctx, cancel := context.WithCancel(parentOrBackground(parent))
	m.cancel = cancel
	m.gen++
	gen := m.gen
	m.mu.Unlock()

	m.ErrorMessage.Set("")
	m.Progress.Set(0)
	m.State.Set(StateDownloading)

	go func() {
		err := m.updater.downloadWithPhase(ctx, rel, func(p float64) {
			ui.Post(func() {
				m.mu.Lock()
				current := m.gen == gen
				m.mu.Unlock()
				if current && (m.State.Peek() == StateDownloading || m.State.Peek() == StateVerifying) {
					m.Progress.Set(p)
				}
			})
		}, func(string) {
			ui.Post(func() {
				m.mu.Lock()
				current := m.gen == gen
				m.mu.Unlock()
				if current {
					m.State.Set(StateVerifying)
				}
			})
		})
		ui.Post(func() {
			m.mu.Lock()
			current := m.gen == gen
			m.mu.Unlock()
			if !current {
				return
			}
			if err != nil {
				if errors.Is(err, context.Canceled) && ctx.Err() != nil {
					m.Progress.Set(0)
					m.State.Set(StateIdle)
					return
				}
				m.ErrorMessage.Set(err.Error())
				m.State.Set(StateError)
				return
			}
			m.Progress.Set(1)
			m.State.Set(StateReady)
		})
	}()
}

// Cancel cancels any in-flight check or download and returns the model to Idle
// immediately. Late callbacks from superseded operations are ignored.
func (m *UpdaterModel) Cancel() {
	m.mu.Lock()
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
	}
	m.gen++
	m.mu.Unlock()
	m.Progress.Set(0)
	m.ErrorMessage.Set("")
	m.State.Set(StateIdle)
}

func parentOrBackground(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
}
