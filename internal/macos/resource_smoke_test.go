package macos

import (
	"context"
	"fmt"
	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"os"
	"os/exec"
	"runtime"
	"testing"
	"time"

	"github.com/amuluze/kite/ui"
)

const resourceSmokeEnv = "KITE_NATIVE_RESOURCE_SMOKE"

func TestNativeResourceBaselineMainThreadSmoke(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^$")
	cmd.Env = append(os.Environ(), resourceSmokeEnv+"=1")
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("native resource smoke timed out: %v\n%s", ctx.Err(), out)
	}
	if err != nil {
		t.Fatalf("native resource smoke failed: %v\n%s", err, out)
	}
	t.Logf("resource baseline smoke output:\n%s", out)
}

func runResourceBaselineMainThreadSmoke() error {
	load()
	if !isMainThread() {
		return fmt.Errorf("resource smoke entry is not on main OS thread")
	}
	a, err := NewApp()
	if err != nil {
		return err
	}

	var dateSinceFn func(obj id, s objc.SEL, interval float64) id
	purego.RegisterFunc(&dateSinceFn, msgSendAddr)
	mainLoop := send(class("NSRunLoop"), "mainRunLoop")
	pump := func(sec float64) {
		deadline := dateSinceFn(class("NSDate"), sel("dateWithTimeIntervalSinceNow:"), sec)
		send(mainLoop, "runUntilDate:", uintptr(deadline))
	}

	b0 := ResourceStats()
	pump(0.01)
	b0 = ResourceStats()
	fmt.Printf("BASELINE %+v\n", b0)

	// 1. Menu churn: 100 menu rebuilds must NOT accumulate menuEntries tags.
	menus := []MenuSpec{{
		Title: "ChurnMenu",
		Items: []MenuItemSpec{
			{Title: "Alpha", OnClick: func() {}},
			{Title: "Beta", OnClick: func() {}},
		},
	}}
	var tagsAfterFirst int
	for i := 0; i < 100; i++ {
		if err := a.SetMenu(menus); err != nil {
			return fmt.Errorf("SetMenu iteration %d failed: %w", i, err)
		}
		pump(0.002)
		if i == 0 {
			tagsAfterFirst = ResourceStats().MenuItemTags
		}
	}
	midMenu := ResourceStats()
	if midMenu.MenuItemTags != tagsAfterFirst {
		return fmt.Errorf("menu tags accumulated across 100 SetMenu calls: first=%d after100=%d", tagsAfterFirst, midMenu.MenuItemTags)
	}
	// Restore empty menu -> tags return to baseline.
	if err := a.SetMenu(nil); err != nil {
		return err
	}
	pump(0.01)
	afterMenuClear := ResourceStats()
	if afterMenuClear.MenuItemTags != b0.MenuItemTags {
		return fmt.Errorf("menu tags did not return to baseline after clearing menu: base=%d got=%d", b0.MenuItemTags, afterMenuClear.MenuItemTags)
	}
	fmt.Printf("MENU_BASELINE_OK tagsAfterFirst=%d after100=%d afterClear=%d\n", tagsAfterFirst, midMenu.MenuItemTags, afterMenuClear.MenuItemTags)

	// 2. Window churn: 200 real NSWindow create/close cycles -> registries return to baseline.
	const winCycles = 200
	for i := 0; i < winCycles; i++ {
		w, err := a.NewWindow(WindowOptions{Title: "CycleWin", Width: 140, Height: 100}, Callbacks{})
		if err != nil || w == nil {
			return fmt.Errorf("NewWindow cycle %d failed: %v", i, err)
		}
		w.Close()
		pump(0.002)
	}
	pump(0.08)
	afterWin := ResourceStats()
	fmt.Printf("WINDOW_CHURN cycles=%d baseline_open=%d after_open=%d baseline_wreg=%d after_wreg=%d baseline_vreg=%d after_vreg=%d\n",
		winCycles, b0.OpenWindows, afterWin.OpenWindows, b0.WindowRegistry, afterWin.WindowRegistry, b0.ViewRegistry, afterWin.ViewRegistry)
	if afterWin.OpenWindows != b0.OpenWindows || afterWin.WindowRegistry != b0.WindowRegistry || afterWin.ViewRegistry != b0.ViewRegistry {
		return fmt.Errorf("window registries did not return to baseline after %d open/close cycles: base=%+v after=%+v", winCycles, b0, afterWin)
	}

	// 3. Image cache bounded under burst beyond maxCachedImages entries.
	const burst = maxCachedImages + 96
	px := make([]byte, 8*8*4)
	for i := range px {
		px[i] = byte(i * 7)
	}
	for i := 0; i < burst; i++ {
		im, err := ui.NewImage(8, 8, px)
		if err != nil {
			return err
		}
		_ = cgImageForImage(im)
	}
	cgImageCache.mu.Lock()
	cached := len(cgImageCache.entries)
	bytesUsed := cgImageCache.bytes
	cgImageCache.mu.Unlock()
	fmt.Printf("IMAGE_CACHE burst=%d cached=%d (limit %d) bytes=%d (limit %d)\n", burst, cached, maxCachedImages, bytesUsed, maxCachedImageBytes)
	if cached > maxCachedImages || bytesUsed > maxCachedImageBytes {
		return fmt.Errorf("image cache exceeded bounded budget: entries=%d/%d bytes=%d/%d", cached, maxCachedImages, bytesUsed, maxCachedImageBytes)
	}

	_ = runtime.LockOSThread
	return nil
}
