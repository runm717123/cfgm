package files

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"github.com/fsnotify/fsnotify"
)

// Watch monitors only the selected candidate and its resolved target. A one-second
// recheck also restores directory watches after removal or transient failures.
func Watch(ctx context.Context, path string) <-chan struct{} {
	changes := make(chan struct{}, 1)
	initial := fingerprint(path)
	go func() {
		defer close(changes)
		watcher, _ := fsnotify.NewWatcher()
		if watcher != nil {
			defer watcher.Close()
		}
		var events <-chan fsnotify.Event
		var errors <-chan error
		if watcher != nil {
			events = watcher.Events
			errors = watcher.Errors
		}
		watched := map[string]bool{}
		target := ""
		reconcile := func() {
			a := Inspect(path)
			target = a.Target
			wanted := map[string]bool{filepath.Dir(path): true}
			if target != "" {
				wanted[filepath.Dir(target)] = true
			}
			if watcher == nil {
				return
			}
			for dir := range watched {
				if !wanted[dir] {
					watcher.Remove(dir)
					delete(watched, dir)
				}
			}
			for dir := range wanted {
				if !watched[dir] {
					if err := watcher.Add(dir); err == nil {
						watched[dir] = true
					}
				}
			}
		}
		signal := func() {
			select {
			case changes <- struct{}{}:
			default:
			}
		}
		reconcile()
		last := initial
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case event, ok := <-events:
				if !ok {
					events = nil
					continue
				}
				if event.Has(fsnotify.Remove) || event.Has(fsnotify.Rename) {
					delete(watched, event.Name)
				}
				if event.Name == path || event.Name == target || event.Name == filepath.Dir(path) || event.Name == filepath.Dir(target) {
					reconcile()
					last = fingerprint(path)
					signal()
				}
			case _, ok := <-errors:
				if !ok {
					errors = nil
					continue
				}
				for dir := range watched {
					watcher.Remove(dir)
					delete(watched, dir)
				}
				reconcile()
				signal()
			case <-ticker.C:
				current := fingerprint(path)
				if current != last {
					last = current
					signal()
				}
				reconcile()
			}
		}
	}()
	return changes
}

type stamp struct {
	Target   string
	Status   Status
	Size     int64
	Modified time.Time
	Mode     os.FileMode
}

func fingerprint(path string) stamp {
	a := Inspect(path)
	s := stamp{Target: a.Target, Status: a.Status}
	if st, err := os.Stat(path); err == nil {
		s.Size = st.Size()
		s.Modified = st.ModTime()
		s.Mode = st.Mode()
	}
	return s
}
