//go:build linux || darwin

package unix_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"cfgm/internal/files"
)

func TestWatchResolvedTargetParent(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(t.TempDir(), "target")
	candidate := filepath.Join(dir, "link")
	os.WriteFile(target, []byte("old"), 0600)
	if err := os.Symlink(target, candidate); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	changes := files.Watch(ctx, candidate)
	time.Sleep(100 * time.Millisecond)
	os.WriteFile(target, []byte("new"), 0600)
	select {
	case <-changes:
	case <-time.After(1800 * time.Millisecond):
		t.Fatal("resolved target change missed")
	}
}
