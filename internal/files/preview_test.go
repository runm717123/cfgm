package files

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPreviewFormatsAndControls(t *testing.T) {
	for _, ext := range []string{".toml", ".json", ".fish", ".lua", ".conf", ".txt"} {
		p := filepath.Join(t.TempDir(), "config"+ext)
		raw := []byte("# comment\n[user]\nname = 'fixture'\n\x1b[2J\x00\rhello\tthere\n")
		os.WriteFile(p, raw, 0600)
		page := Preview(p, "git", 0)
		if page.Status != Available || !strings.Contains(page.Plain, `\x1b`) || strings.Contains(page.Plain, "\x1b") || !strings.Contains(page.Plain, `\x00`) {
			t.Fatalf("%s: %+v", ext, page)
		}
		got, _ := os.ReadFile(p)
		if !bytes.Equal(raw, got) {
			t.Fatal("preview changed bytes")
		}
		if ext != ".txt" && !strings.Contains(page.Styled, "\x1b[") {
			t.Fatalf("no highlighting for %s", ext)
		}
	}
}
func TestBoundedPages(t *testing.T) {
	p := filepath.Join(t.TempDir(), "large.txt")
	os.WriteFile(p, bytes.Repeat([]byte("x"), PageBytes*3), 0600)
	a := Preview(p, "custom", 0)
	b := Preview(p, "custom", 1)
	if len(a.Plain) > PageBytes+10 || !a.More || b.Offset != PageBytes {
		t.Fatalf("%+v %+v", a, b)
	}
	os.Remove(p)
	if page := Preview(p, "custom", 0); page.Status != Missing || page.Plain != "" {
		t.Fatal(page)
	}
}

func TestBinaryPlistPreviewHasAnExplicitStatus(t *testing.T) {
	p := filepath.Join(t.TempDir(), "preferences.plist")
	raw := []byte("bplist00\x00\x01\x02")
	os.WriteFile(p, raw, 0600)
	page := Preview(p, "tool", 0)
	if !strings.Contains(page.Plain, "Binary configuration file") || strings.Contains(page.Plain, "bplist00") || page.More || page.Styled != page.Plain {
		t.Fatal(page)
	}
	after, _ := os.ReadFile(p)
	if !bytes.Equal(after, raw) {
		t.Fatal("preview changed binary preferences")
	}
}
