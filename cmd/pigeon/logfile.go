package main

import (
	"os"
	"path/filepath"
	"sync"
	"time"
)

// dailyLogWriter appends to pigeon-YYYY-MM-DD.log inside dir and switches to a
// new file when the local date rolls over.
type dailyLogWriter struct {
	dir string
	now func() time.Time

	mu  sync.Mutex
	day string
	f   *os.File
}

func newDailyLogWriter(dir string) (*dailyLogWriter, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return &dailyLogWriter{dir: dir, now: time.Now}, nil
}

func (w *dailyLogWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	day := w.now().Format("2006-01-02")
	if w.f == nil || w.day != day {
		if w.f != nil {
			_ = w.f.Close()
		}
		w.f, w.day = nil, ""
		f, err := os.OpenFile(filepath.Join(w.dir, "pigeon-"+day+".log"),
			os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
		if err != nil {
			return 0, err
		}
		w.f, w.day = f, day
	}
	return w.f.Write(p)
}

func (w *dailyLogWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.f == nil {
		return nil
	}
	err := w.f.Close()
	w.f, w.day = nil, ""
	return err
}
