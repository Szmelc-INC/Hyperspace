package history

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
)

// WatchOpts tunes Watch.
type WatchOpts struct {
	Debounce  time.Duration     // wait this long after the last event of a file (default 1s)
	Rescan    time.Duration     // full snap this often, catching missed events (default 15m)
	OnVersion func(Version)     // a new version was stored
	OnError   func(error)       // a capture or watch error (the watcher keeps going)
	OnRescan  func(int)         // after every rescan, with the number of new versions
	Roots     func() []string   // tracked roots, re-read at every rescan and when the tracked list changes
	Ready     func(watched int) // the first watches are in place
	Tick      <-chan time.Time  // tests drive the debounce clock; nil = real 250ms ticker
}

// Watch versions every change under the tracked roots until ctx ends: files
// written in an editor, replaced by an atomic save, created or deleted. The
// store directory is watched too: when `history track` rewrites the tracked
// list, new roots are watched and snapped at once.
func (s *Store) Watch(ctx context.Context, o WatchOpts) error {
	if o.Debounce == 0 {
		o.Debounce = time.Second
	}
	if o.Rescan == 0 {
		o.Rescan = 15 * time.Minute
	}
	report := func(err error) {
		if err != nil && o.OnError != nil {
			o.OnError(err)
		}
	}
	w, err := fsnotify.NewBufferedWatcher(4096)
	if err != nil {
		return err
	}
	defer w.Close()

	var dirRoots []string
	files := map[string]bool{} // tracked single files (watched through their directory)
	watched := map[string]bool{}
	addDir := func(dir string) {
		_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil || !d.IsDir() {
				return nil
			}
			if p != dir && (Skip(d.Name()) || Checkout(p)) || p == s.Dir {
				return filepath.SkipDir
			}
			if !watched[p] {
				if err := w.Add(p); err == nil {
					watched[p] = true
				}
			}
			return nil
		})
	}
	roots := map[string]bool{} // the roots of the last setup
	setup := func() (added []string) {
		dirRoots = dirRoots[:0]
		files = map[string]bool{}
		prev := roots
		roots = map[string]bool{}
		for _, r := range o.Roots() {
			roots[r] = true
			if !prev[r] {
				added = append(added, r)
			}
			fi, err := os.Stat(r)
			switch {
			case err == nil && fi.IsDir():
				dirRoots = append(dirRoots, r)
				addDir(r)
			default: // a file, or not there yet: watch its directory
				files[r] = true
				if d := filepath.Dir(r); !watched[d] {
					if err := w.Add(d); err == nil {
						watched[d] = true
					}
				}
			}
		}
		return added
	}
	interesting := func(p string) bool {
		if files[p] {
			return true
		}
		for _, r := range dirRoots {
			if strings.HasPrefix(p, r+string(os.PathSeparator)) {
				rel := strings.TrimPrefix(p, r+string(os.PathSeparator))
				for _, part := range strings.Split(rel, string(os.PathSeparator)) {
					if Skip(part) {
						return false
					}
				}
				return !inCheckout(r, p) // a clone that appeared after its directory was watched
			}
		}
		return false
	}

	storeDir := filepath.Clean(s.Dir)
	trackedFile := filepath.Clean(s.tracked())
	if err := os.MkdirAll(storeDir, 0o700); err != nil {
		report(err)
	} else if err := w.Add(storeDir); err != nil { // non-recursive: only the tracked list matters
		report(err)
	}
	setup()
	if o.Ready != nil {
		o.Ready(len(watched))
	}
	// baseline: whatever changed while nobody was watching
	if vs, err := s.Snap(o.Roots(), "snap", "watch start"); err != nil {
		report(err)
	} else if o.OnVersion != nil {
		for _, v := range vs {
			o.OnVersion(v)
		}
	}

	tick := o.Tick
	if tick == nil {
		t := time.NewTicker(250 * time.Millisecond)
		defer t.Stop()
		tick = t.C
	}
	rescan := time.NewTicker(o.Rescan)
	defer rescan.Stop()
	pending := map[string]time.Time{}
	for {
		select {
		case <-ctx.Done():
			return nil
		case ev, ok := <-w.Events:
			if !ok {
				return nil
			}
			p := filepath.Clean(ev.Name)
			if filepath.Dir(p) == storeDir { // the store's own files: never versioned
				if p == trackedFile && (ev.Has(fsnotify.Create) || ev.Has(fsnotify.Write)) {
					// watches go in before the snap: no edit in between is missed
					if added := setup(); len(added) > 0 {
						vs, err := s.Snap(added, "snap", "track")
						report(err)
						if o.OnVersion != nil {
							for _, v := range vs {
								o.OnVersion(v)
							}
						}
					}
				}
				continue
			}
			if ev.Has(fsnotify.Create) {
				if fi, err := os.Stat(p); err == nil && fi.IsDir() && interesting(p) {
					addDir(p)
					for _, f := range s.Files([]string{p}) {
						pending[f] = time.Now()
					}
					continue
				}
			}
			if ev.Has(fsnotify.Chmod) && !ev.Has(fsnotify.Write) {
				continue
			}
			if interesting(p) {
				pending[p] = time.Now()
			}
		case err, ok := <-w.Errors:
			if !ok {
				return nil
			}
			report(err)
		case now := <-tick:
			for p, t := range pending {
				if now.Sub(t) < o.Debounce {
					continue
				}
				delete(pending, p)
				v, changed, err := s.Capture(p, "watch", "")
				var sk *ErrSkipped
				switch {
				case err != nil && !asSkipped(err, &sk):
					report(err)
				case changed && o.OnVersion != nil:
					o.OnVersion(v)
				}
			}
		case <-rescan.C:
			setup()
			vs, err := s.Snap(o.Roots(), "rescan", "")
			report(err)
			if o.OnVersion != nil {
				for _, v := range vs {
					o.OnVersion(v)
				}
			}
			if o.OnRescan != nil {
				o.OnRescan(len(vs))
			}
		}
	}
}

func asSkipped(err error, sk **ErrSkipped) bool {
	e, ok := err.(*ErrSkipped)
	if ok {
		*sk = e
	}
	return ok
}
