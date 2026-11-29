package files

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strings"
)

type ContentMatch struct {
	Line int
	Text string
}

// SearchContent examines the complete file and returns each matching line once.
// Regexes spanning several lines are represented by their starting line.
func SearchContent(ctx context.Context, path string, expression *regexp.Regexp) ([]ContentMatch, error) {
	data, err := readSearchText(ctx, path)
	if err != nil {
		return nil, err
	}
	if bytes.HasPrefix(data, []byte("bplist00")) {
		return nil, nil
	}
	positions := expression.FindAllIndex(data, -1)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(positions) == 0 {
		return nil, nil
	}
	starts := []int{0}
	for i, b := range data {
		if b == '\n' {
			starts = append(starts, i+1)
		}
	}
	var matches []ContentMatch
	lastLine := -1
	for _, position := range positions {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		line := sort.Search(len(starts), func(i int) bool { return starts[i] > position[0] }) - 1
		if line == lastLine {
			continue
		}
		end := len(data)
		if line+1 < len(starts) {
			end = starts[line+1] - 1
		}
		matches = append(matches, ContentMatch{Line: line + 1, Text: strings.TrimSuffix(string(data[starts[line]:end]), "\r")})
		lastLine = line
	}
	return matches, nil
}

// PreviewLine returns a window around a content result, including results beyond
// the normal byte-paged preview. Only that window is retained by the terminal.
func PreviewLine(ctx context.Context, path string, line, height int) Page {
	data, err := readSearchText(ctx, path)
	if err != nil {
		status := Inspect(path).Status
		if status == Available {
			status = Inaccessible
		}
		return Page{Status: status}
	}
	if bytes.HasPrefix(data, []byte("bplist00")) {
		return Page{Status: Available, Plain: binaryPreviewMessage, Styled: binaryPreviewMessage}
	}
	lines := strings.Split(string(data), "\n")
	height = max(1, height)
	selected := min(max(0, line-1), len(lines)-1)
	start := max(0, min(selected-height/2, len(lines)-height))
	end := min(len(lines), start+height)
	for i := start; i < end; i++ {
		lines[i] = strings.TrimSuffix(lines[i], "\r")
	}
	text := strings.Join(lines[start:end], "\n")
	return Page{Status: Available, FirstLine: start + 1, Plain: text, Styled: text}
}

func readSearchText(ctx context.Context, path string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	access := Inspect(path)
	if access.Status != Available {
		return nil, fmt.Errorf("%s: %s", path, access.Status)
	}
	f, err := os.Open(access.Target)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	stat, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !stat.Mode().IsRegular() {
		return nil, fmt.Errorf("%s: %s", path, NonRegular)
	}
	var data bytes.Buffer
	buffer := make([]byte, PageBytes)
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		n, err := f.Read(buffer)
		data.Write(buffer[:n])
		if err == io.EOF {
			return data.Bytes(), nil
		}
		if err != nil {
			return nil, err
		}
	}
}
