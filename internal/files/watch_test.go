package files

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWatchLifecycle(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "config")
	os.WriteFile(p, []byte("old"), 0600)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	changes := Watch(ctx, p)
	time.Sleep(100 * time.Millisecond)
	check := func(action func()) {
		t.Helper()
		for len(changes) > 0 {
			<-changes
		}
		action()
		select {
		case <-changes:
		case <-time.After(1800 * time.Millisecond):
			t.Fatal("refresh missed")
		}
	}
	check(func() { os.WriteFile(p, []byte("new"), 0600) })
	check(func() {
		tmp := filepath.Join(dir, "replacement")
		os.WriteFile(tmp, []byte("replacement"), 0600)
		os.Rename(tmp, p)
	})
	check(func() { os.Remove(p) })
	check(func() { os.WriteFile(p, []byte("back"), 0600) })
}
func TestWatchRecovery(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "missing")
	p := filepath.Join(dir, "config")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	changes := Watch(ctx, p)
	os.Mkdir(dir, 0700)
	os.WriteFile(p, []byte("new"), 0600)
	select {
	case <-changes:
	case <-time.After(1800 * time.Millisecond):
		t.Fatal("fallback failed")
	}
}
