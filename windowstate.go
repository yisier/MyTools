package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/adrg/xdg"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	minWindowWidth      = 960
	minWindowHeight     = 640
	defaultWindowWidth  = 1200
	defaultWindowHeight = 800
)

type windowState struct {
	Width     int  `json:"width"`
	Height    int  `json:"height"`
	X         int  `json:"x"`
	Y         int  `json:"y"`
	Maximised bool `json:"maximised"`
}

func stateFile() string {
	return filepath.Join(xdg.ConfigHome, "mytools", "window-state.json")
}

func loadWindowState() *windowState {
	data, err := os.ReadFile(stateFile())
	if err != nil {
		return nil
	}

	var st windowState
	if err := json.Unmarshal(data, &st); err != nil {
		return nil
	}
	if st.Width < minWindowWidth || st.Height < minWindowHeight {
		return nil
	}
	return &st
}

func saveWindowState(st *windowState) {
	dir := filepath.Dir(stateFile())
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	data, err := json.Marshal(st)
	if err != nil {
		return
	}
	_ = os.WriteFile(stateFile(), data, 0o644)
}

func captureWindowState(ctx context.Context) *windowState {
	st := &windowState{Maximised: runtime.WindowIsMaximised(ctx)}
	if st.Maximised {
		st.Width = defaultWindowWidth
		st.Height = defaultWindowHeight
	} else {
		st.Width, st.Height = runtime.WindowGetSize(ctx)
		st.X, st.Y = runtime.WindowGetPosition(ctx)
	}
	return st
}

type windowStateTracker struct {
	ctx  context.Context
	mu   sync.Mutex
	last windowState

	stopOnce sync.Once
	stopCh   chan struct{}
	doneCh   chan struct{}
}

func newWindowStateTracker(ctx context.Context, initial *windowState) *windowStateTracker {
	t := &windowStateTracker{
		ctx:    ctx,
		stopCh: make(chan struct{}),
		doneCh: make(chan struct{}),
	}
	if initial != nil {
		t.last = *initial
	}
	return t
}

func (t *windowStateTracker) start() {
	go func() {
		defer close(t.doneCh)
		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-t.stopCh:
				return
			case <-ticker.C:
				t.saveNow()
			}
		}
	}()
}

func (t *windowStateTracker) stop() {
	t.stopOnce.Do(func() {
		close(t.stopCh)
	})
	<-t.doneCh
}

func (t *windowStateTracker) saveNow() {
	t.mu.Lock()
	defer t.mu.Unlock()

	if runtime.WindowIsMinimised(t.ctx) {
		return
	}
	st := captureWindowState(t.ctx)
	if *st == t.last {
		return
	}
	saveWindowState(st)
	t.last = *st
}
