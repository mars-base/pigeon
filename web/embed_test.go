package web

import (
	"io/fs"
	"regexp"
	"testing"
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
