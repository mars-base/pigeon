package api

import (
	"fmt"
	"io/fs"
	"net/http"
	"strings"
	"sync"
	"time"
)

const reloadScript = `(() => {
  const es = new EventSource('/__reload');
  es.onmessage = (ev) => { if (ev.data === 'reload') location.reload(); };
})();`

type devReloader struct {
	mu      sync.Mutex
	clients map[chan struct{}]struct{}
}

func newDevReloader() *devReloader {
	return &devReloader{clients: map[chan struct{}]struct{}{}}
}

func (d *devReloader) subscribe() chan struct{} {
	ch := make(chan struct{}, 1)
	d.mu.Lock()
	d.clients[ch] = struct{}{}
	d.mu.Unlock()
	return ch
}

func (d *devReloader) unsubscribe(ch chan struct{}) {
	d.mu.Lock()
	delete(d.clients, ch)
	d.mu.Unlock()
}

func (d *devReloader) broadcast() {
	d.mu.Lock()
	defer d.mu.Unlock()
	for ch := range d.clients {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

// watch polls the web directory (fs.FS has no change notifications) and
// asks connected browsers to reload when any file changes.
func (d *devReloader) watch(fsys fs.FS) {
	var last string
	for {
		sig := treeSignature(fsys)
		if last != "" && sig != last {
			d.broadcast()
		}
		last = sig
		time.Sleep(400 * time.Millisecond)
	}
}

func treeSignature(fsys fs.FS) string {
	var max time.Time
	var size int64
	var count int
	_ = fs.WalkDir(fsys, ".", func(path string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return nil
		}
		info, err := e.Info()
		if err != nil {
			return nil
		}
		if info.ModTime().After(max) {
			max = info.ModTime()
		}
		size += info.Size()
		count++
		return nil
	})
	return fmt.Sprintf("%d|%d|%s", count, size, max.Format(time.RFC3339Nano))
}

func (d *devReloader) handleSSE(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-store")
	h.Set("Connection", "keep-alive")
	ch := d.subscribe()
	defer d.unsubscribe(ch)
	fmt.Fprint(w, "retry: 500\n\n")
	fl.Flush()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ch:
			fmt.Fprint(w, "data: reload\n\n")
			fl.Flush()
		}
	}
}

func (d *devReloader) handleScript(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	fmt.Fprint(w, reloadScript)
}

// static serves the web directory with caching disabled and injects the
// reload client into index.html.
func (d *devReloader) static(fsys fs.FS) http.Handler {
	next := http.FileServerFS(fsys)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if r.URL.Path == "/" || r.URL.Path == "/index.html" {
			data, err := fs.ReadFile(fsys, "index.html")
			if err == nil {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				_, _ = w.Write([]byte(strings.Replace(string(data), "</body>",
					"<script src=\"/__reload.js\"></script>\n</body>", 1)))
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
