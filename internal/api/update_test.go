package api

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"testing"
	"time"
)

func TestParseVersion(t *testing.T) {
	cases := []struct {
		in   string
		want [3]int
		ok   bool
	}{
		{"0.2.0", [3]int{0, 2, 0}, true},
		{"v0.2.1", [3]int{0, 2, 1}, true},
		{"0.2.0-dirty-20261208-1030", [3]int{0, 2, 0}, true},
		{"1.10.3", [3]int{1, 10, 3}, true},
		{"0.2", [3]int{}, false},
		{"0.2.x", [3]int{}, false},
		{"", [3]int{}, false},
		{"dev", [3]int{}, false},
	}
	for _, c := range cases {
		got, ok := parseVersion(c.in)
		if ok != c.ok || (ok && got != c.want) {
			t.Errorf("parseVersion(%q) = %v, %v; want %v, %v", c.in, got, ok, c.want, c.ok)
		}
	}
}

func TestNewerVersion(t *testing.T) {
	cases := []struct {
		latest, current string
		want            bool
	}{
		{"v0.3.0", "0.2.0", true},
		{"v0.2.1", "0.2.0-dirty-20261208-1030", true},
		{"v0.2.0", "0.2.0", false},
		{"v0.1.9", "0.2.0", false},
		{"v1.0.0", "0.9.9", true},
		{"latest", "0.2.0", false},
		{"v0.3.0", "dev", false},
	}
	for _, c := range cases {
		if got := newerVersion(c.latest, c.current); got != c.want {
			t.Errorf("newerVersion(%q, %q) = %v, want %v", c.latest, c.current, got, c.want)
		}
	}
}

type updateResponse struct {
	Current         string `json:"current"`
	Latest          string `json:"latest"`
	UpdateAvailable bool   `json:"updateAvailable"`
	URL             string `json:"url"`
	Checking        bool   `json:"checking"`
}

func waitUpdate(t *testing.T, h http.Handler, done chan struct{}) updateResponse {
	t.Helper()
	// The first request kicks off the background check.
	rec := request(t, h, http.MethodGet, "/api/update", nil, loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("background release check did not finish")
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		rec := request(t, h, http.MethodGet, "/api/update", nil, loopbackAddr, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		got := decode[updateResponse](t, rec)
		if !got.Checking || time.Now().After(deadline) {
			return got
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func stubRelease(t *testing.T, tag, page string, err error) chan struct{} {
	t.Helper()
	done := make(chan struct{})
	var once sync.Once
	old := fetchLatestRelease
	fetchLatestRelease = func(context.Context) (string, string, error) {
		once.Do(func() { close(done) })
		return tag, page, err
	}
	t.Cleanup(func() { fetchLatestRelease = old })
	return done
}

func TestCheckUpdateFindsNewerRelease(t *testing.T) {
	s, h := newTestHandler(t)
	s.Version = "0.1.0"
	done := stubRelease(t, "v0.2.0", "https://example.com/release", nil)

	// The first response must be immediate; the GitHub call runs in the background.
	rec := request(t, h, http.MethodGet, "/api/update", nil, loopbackAddr, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if first := decode[updateResponse](t, rec); first.Current != "0.1.0" {
		t.Fatalf("current = %q", first.Current)
	}

	got := waitUpdate(t, h, done)
	if got.Current != "0.1.0" || got.Latest != "v0.2.0" || !got.UpdateAvailable {
		t.Fatalf("update = %+v", got)
	}
	if got.URL != "https://example.com/release" {
		t.Fatalf("url = %q", got.URL)
	}
}

func TestCheckUpdateFailureIsQuiet(t *testing.T) {
	s, h := newTestHandler(t)
	s.Version = "0.1.0"
	done := stubRelease(t, "", "", errors.New("offline"))

	got := waitUpdate(t, h, done)
	if got.Latest != "" || got.UpdateAvailable {
		t.Fatalf("update = %+v", got)
	}
}
