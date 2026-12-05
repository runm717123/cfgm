package files

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestContentSearchReadsWholeFileAndReportsMatchingLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	raw := strings.Repeat("padding\n", PageBytes/4) + "model = 'model-a' # model\nsmall_model = 'small'\nMODEL = 'upper'\n"
	if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		query string
		want  int
	}{{"model", 2}, {`\bmodel\b`, 1}, {"(?i)model", 3}, {"(?m)^MODEL", 1}, {"missing", 0}} {
		matches, err := SearchContent(context.Background(), path, regexp.MustCompile(tc.query))
		if err != nil || len(matches) != tc.want {
			t.Fatalf("%q: %+v %v", tc.query, matches, err)
		}
		if len(matches) > 0 && matches[0].Line <= PageBytes/4 {
			t.Fatal("matching line number was lost", matches)
		}
	}
	after, err := os.ReadFile(path)
	if err != nil || string(after) != raw {
		t.Fatal("search changed file contents", err)
	}
}

func TestContentSearchHasNoLineLengthLimitAndCanPreviewLateMatches(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	raw := strings.Repeat("x", 100000) + "needle\r\nfirst\nsecond\nneedle last\n"
	if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	matches, err := SearchContent(context.Background(), path, regexp.MustCompile("needle"))
	if err != nil || len(matches) != 2 || matches[0].Line != 1 || matches[1].Line != 4 || strings.HasSuffix(matches[0].Text, "\r") {
		t.Fatalf("%+v %v", matches, err)
	}
	page := PreviewLine(context.Background(), path, 4, 3)
	if page.Status != Available || page.FirstLine > 4 || !strings.Contains(page.Plain, "needle last") {
		t.Fatal(page)
	}
}

func TestContentSearchCancellationMissingFilesAndBinaryPlists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte("needle\n"), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := SearchContent(ctx, path, regexp.MustCompile("needle")); !errors.Is(err, context.Canceled) {
		t.Fatal("cancelled search continued", err)
	}
	if _, err := SearchContent(context.Background(), path+".missing", regexp.MustCompile("needle")); err == nil {
		t.Fatal("missing file was silently searched")
	}
	raw := []byte("bplist00\x00needle")
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	matches, err := SearchContent(context.Background(), path, regexp.MustCompile("needle"))
	if err != nil || len(matches) != 0 {
		t.Fatalf("binary preferences returned text matches: %+v %v", matches, err)
	}
	after, _ := os.ReadFile(path)
	if !bytes.Equal(after, raw) {
		t.Fatal("search rewrote binary preferences")
	}
}

func TestContentPreviewBoundsLongLinesAndKeepsTheMatch(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	longLine := strings.Repeat("x", PageBytes*8)
	raw := longLine + "\nneedle\n" + longLine + "\ntrailing data\n"
	if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	page := PreviewLine(context.Background(), path, 2, 3)
	if page.Status != Available || len(page.Plain) > PageBytes {
		t.Fatalf("preview status = %s, size = %d, limit = %d", page.Status, len(page.Plain), PageBytes)
	}
	lines := strings.Split(page.Plain, "\n")
	if page.FirstLine != 1 || len(lines) != 3 || lines[1] != "needle" {
		t.Fatal("preview lost the selected line or its line number")
	}
}

func TestContentPreviewBalancesContextAtEndOfFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte("first\nsecond\r\nthird\nfourth\nneedle"), 0600); err != nil {
		t.Fatal(err)
	}
	page := PreviewLine(context.Background(), path, 5, 4)
	if page.FirstLine != 2 || page.Plain != "second\nthird\nfourth\nneedle" {
		t.Fatalf("unexpected end-of-file preview: line %d, %q", page.FirstLine, page.Plain)
	}
}

func TestContentPreviewTrimsCRLFAcrossReadChunks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	line := strings.Repeat("x", 4095)
	if err := os.WriteFile(path, []byte(line+"\r\nneedle"), 0600); err != nil {
		t.Fatal(err)
	}
	page := PreviewLine(context.Background(), path, 2, 2)
	if page.Status != Available || page.Plain != line+"\nneedle" {
		t.Fatal("preview did not normalize the line ending across chunks")
	}
}
