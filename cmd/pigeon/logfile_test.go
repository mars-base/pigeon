package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDailyLogWriterRotatesByDate(t *testing.T) {
	dir := t.TempDir()
	w, err := newDailyLogWriter(dir)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 1, 23, 59, 0, 0, time.Local)
	w.now = func() time.Time { return now }

	if _, err := w.Write([]byte("day one\n")); err != nil {
		t.Fatal(err)
	}
	now = now.Add(2 * time.Minute) // crosses local midnight
	if _, err := w.Write([]byte("day two\n")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	if got := read("pigeon-2026-12-01.log"); got != "day one\n" {
		t.Errorf("2026-12-01 log = %q, want %q", got, "day one\n")
	}
	if got := read("pigeon-2026-12-02.log"); got != "day two\n" {
		t.Errorf("2026-12-02 log = %q, want %q", got, "day two\n")
	}
}

func TestDailyLogWriterAppendsAcrossRestarts(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 2, 9, 0, 0, 0, time.Local)
	for _, line := range []string{"one\n", "two\n"} {
		w, err := newDailyLogWriter(dir)
		if err != nil {
			t.Fatal(err)
		}
		w.now = func() time.Time { return now }
		if _, err := w.Write([]byte(line)); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
	}
	b, err := os.ReadFile(filepath.Join(dir, "pigeon-2026-12-02.log"))
	if err != nil {
		t.Fatal(err)
	}
	if got := string(b); got != "one\ntwo\n" {
		t.Errorf("log = %q, want %q", got, "one\ntwo\n")
	}
}
