package api

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	// The releases/latest redirect is used instead of the REST API so the
	// check is not bound by the unauthenticated API rate limit.
	latestReleaseURL   = "https://github.com/mars-base/pigeon/releases/latest"
	updateFetchTimeout = 4 * time.Second
	updateCacheTTL     = time.Hour
	updateRetryTTL     = 10 * time.Minute
)

// updateClient is dedicated to the release check so a slow GitHub response
// can never hold up IMAP/SMTP or other API traffic.
var updateClient = func() *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	return &http.Client{
		Timeout:   updateFetchTimeout,
		Transport: tr,
		// Stop at the redirect: the Location header names the latest tag.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}()

// fetchLatestRelease is a variable so tests can stub the network call.
var fetchLatestRelease = fetchLatestReleaseHTTP

func fetchLatestReleaseHTTP(ctx context.Context) (tag, page string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, latestReleaseURL, nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("User-Agent", "pigeon")
	resp, err := updateClient.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusFound && resp.StatusCode != http.StatusMovedPermanently {
		return "", "", fmt.Errorf("github releases: %s", resp.Status)
	}
	u, err := req.URL.Parse(resp.Header.Get("Location"))
	if err != nil {
		return "", "", err
	}
	const marker = "/releases/tag/"
	i := strings.Index(u.Path, marker)
	if i < 0 || i+len(marker) == len(u.Path) {
		return "", "", fmt.Errorf("github releases: unexpected redirect %q", u)
	}
	return u.Path[i+len(marker):], u.String(), nil
}

// handleCheckUpdate answers immediately from the cached result and lets a
// background goroutine talk to GitHub, so the UI never waits on the network.
func (s *Server) handleCheckUpdate(w http.ResponseWriter, r *http.Request) {
	s.startUpdateCheck()
	s.updateMu.Lock()
	latest, page, checking := s.updateTag, s.updateURL, s.updateRefreshing
	s.updateMu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{
		"current":         s.Version,
		"latest":          latest,
		"updateAvailable": latest != "" && newerVersion(latest, s.Version),
		"url":             page,
		"checking":        checking,
	})
}

func (s *Server) startUpdateCheck() {
	s.updateMu.Lock()
	ttl := updateRetryTTL
	if s.updateTag != "" {
		ttl = updateCacheTTL
	}
	if s.updateRefreshing || (!s.updateAt.IsZero() && time.Since(s.updateAt) < ttl) {
		s.updateMu.Unlock()
		return
	}
	s.updateRefreshing = true
	s.updateMu.Unlock()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), updateFetchTimeout)
		defer cancel()
		tag, page, err := fetchLatestRelease(ctx)
		s.updateMu.Lock()
		defer s.updateMu.Unlock()
		s.updateRefreshing = false
		s.updateAt = time.Now()
		if err != nil {
			s.Log.Debug("release check failed", "err", err)
			s.updateTag, s.updateURL = "", ""
			return
		}
		s.updateTag, s.updateURL = tag, page
	}()
}

// newerVersion reports whether latest is a later x.y.z than current.
// A missing or unparsable version on either side never reports an update.
func newerVersion(latest, current string) bool {
	l, ok := parseVersion(latest)
	if !ok {
		return false
	}
	c, ok := parseVersion(current)
	if !ok {
		return false
	}
	for i := range l {
		if l[i] != c[i] {
			return l[i] > c[i]
		}
	}
	return false
}

// parseVersion reads the leading x.y.z triplet, ignoring a "v" prefix and
// any suffix such as -dirty build metadata.
func parseVersion(v string) ([3]int, bool) {
	var out [3]int
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	i := 0
	for part := 0; part < 3; part++ {
		start := i
		for i < len(v) && v[i] >= '0' && v[i] <= '9' {
			i++
		}
		if start == i {
			return out, false
		}
		n, err := strconv.Atoi(v[start:i])
		if err != nil {
			return out, false
		}
		out[part] = n
		if part < 2 {
			if i >= len(v) || v[i] != '.' {
				return out, false
			}
			i++
		}
	}
	return out, true
}
