package bridge

import (
	"context" // Added context import
	"os"
	"path/filepath"
	"time"
)

func (b *Bridge) startJanitor(ctx context.Context, interval time.Duration, maxAge time.Duration) {
	ticker := time.NewTicker(interval)

	// Run once immediately
	go b.cleanup(maxAge)

	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done(): // Changed to use ctx.Done()
				return
			case <-ticker.C:
				b.cleanup(maxAge)
			}
		}
	}()
}

// cancelChan helper to wrap Context Done channel
// func (b *Bridge) cancelChan() <-chan struct{} { // Removed cancelChan function
// 	// If we don't store the ctx, we can't select on it easily in this method signature
// 	// But b.cancel is a func. Let's assume the run loop manages lifecycle.
// 	// We'll create a dedicated stop channel in Bridge struct later or just use a select loop in Start.
// 	// For now, let's just use a simple approach: if b.UI is stopped? No.
// 	// Better: Pass ctx to startJanitor.
// 	return nil
// }

func (b *Bridge) cleanup(maxAge time.Duration) {
	dir := "./tmp"
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}

	threshold := time.Now().Add(-maxAge)
	deleted := 0

	for _, e := range entries {
		info, err := e.Info()
		if err != nil {
			continue
		}
		if info.ModTime().Before(threshold) {
			os.Remove(filepath.Join(dir, e.Name()))
			deleted++
		}
	}

	if deleted > 0 {
		b.logInfo("Janitor: Cleaned %d old media files.", deleted)
	}
}
