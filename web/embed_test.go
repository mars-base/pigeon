package web

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"github.com/mars-base/pigeon/internal/i18n"
)

var scriptSrcRe = regexp.MustCompile(`<script src="/([^"]+)"`)

func TestIndexScriptsEmbedded(t *testing.T) {
	index, err := FS.ReadFile("index.html")
	if err != nil {
		t.Fatalf("read index.html: %v", err)
	}
	matches := scriptSrcRe.FindAllStringSubmatch(string(index), -1)
	if len(matches) == 0 {
		t.Fatal("index.html references no scripts")
	}
	for _, m := range matches {
		if _, err := fs.Stat(FS, m[1]); err != nil {
			t.Errorf("script /%s is referenced by index.html but not embedded: %v", m[1], err)
		}
	}
}

// A language that loses its generated file would silently render English, so
// every file that does exist must belong to the registry, and English must
// stay inlined (loadLang() never requests /app/i18n/en.js).
func TestLanguageFilesEmbedded(t *testing.T) {
	entries, err := fs.ReadDir(FS, "app/i18n")
	if err != nil {
		t.Fatalf("read app/i18n: %v", err)
	}
	for _, e := range entries {
		code, ok := strings.CutSuffix(e.Name(), ".js")
		if !ok {
			continue
		}
		if code == i18n.Default {
			t.Errorf("app/i18n/en.js must not exist: English is inlined into i18n.js")
			continue
		}
		if !i18n.Valid(code) {
			t.Errorf("app/i18n/%s.js is embedded but %q is not in internal/i18n.Supported", code, code)
		}
	}
}

var langsEntryRe = regexp.MustCompile(`\{\s*code:\s*'((?:[^'\\]|\\.)*)',\s*label:\s*'((?:[^'\\]|\\.)*)',\s*locale:\s*'((?:[^'\\]|\\.)*)',\s*docs:\s*'((?:[^'\\]|\\.)*)',\s*rtl:\s*(true|false)\s*\}`)

// The client picker and the server whitelist read two different arrays. This
// test fails if scripts/i18n-build.js was not re-run after the Go registry
// changed.
func TestLangRegistryMirrored(t *testing.T) {
	src, err := FS.ReadFile("app/i18n.js")
	if err != nil {
		t.Fatalf("read app/i18n.js: %v", err)
	}
	block := string(src)
	if i := strings.Index(block, "const LANGS = ["); i >= 0 {
		block = block[i:]
	}
	got := langsEntryRe.FindAllStringSubmatch(block, -1)
	if len(got) != len(i18n.Supported) {
		t.Fatalf("LANGS has %d entries, internal/i18n.Supported has %d — run `make i18n-build`",
			len(got), len(i18n.Supported))
	}
	for i, m := range got {
		want := i18n.Supported[i]
		if m[1] != want.Code || m[2] != want.Label || m[3] != want.Locale ||
			m[4] != want.Docs || (m[5] == "true") != want.RTL {
			t.Errorf("LANGS[%d] = %q/%q/%q/%q/%s, registry has %q/%q/%q/%q/%v — run `make i18n-build`",
				i, m[1], m[2], m[3], m[4], m[5],
				want.Code, want.Label, want.Locale, want.Docs, want.RTL)
		}
	}
}
