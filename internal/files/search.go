package files

import (
	"bufio"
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

// PreviewLine streams to a content result and retains at most PageBytes of text.
func PreviewLine(ctx context.Context, path string, line, height int) Page {
	f, err := openSearchFile(ctx, path)
	if err != nil {
		status := Inspect(path).Status
		if status == Available {
			status = Inaccessible
		}
		return Page{Status: status}
	}
	defer f.Close()
	reader := bufio.NewReader(f)
	header, _ := reader.Peek(len("bplist00"))
	if bytes.Equal(header, []byte("bplist00")) {
		return Page{Status: Available, Plain: binaryPreviewMessage, Styled: binaryPreviewMessage}
	}

	line = max(1, line)
	height = min(max(1, height), PageBytes/2)
	// Share the byte budget across rows, with room for line breaks. A long
	// neighboring line cannot consume the space reserved for the match.
	rowBytes := (PageBytes - (height - 1)) / height
	window := make([][]byte, height)
	for row := 1; ; row++ {
		lastRow := row >= height && row >= line && row-line >= (height-1)/2
		slot := (row - 1) % height
		if window[slot] == nil {
			window[slot] = make([]byte, 0, rowBytes)
		}
		text, err := readPreviewRow(ctx, reader, window[slot][:0], lastRow)
		if err != nil && err != io.EOF {
			return Page{Status: Inaccessible}
		}
		window[slot] = text
		if lastRow || err == io.EOF {
			rowCount := min(row, height)
			firstLine := row - rowCount + 1
			rows := make([][]byte, rowCount)
			for i := range rows {
				rows[i] = window[(firstLine-1+i)%height]
			}
			content := string(bytes.Join(rows, []byte("\n")))
			return Page{Status: Available, FirstLine: firstLine, Plain: content, Styled: content}
		}
	}
}

func readPreviewRow(ctx context.Context, reader *bufio.Reader, row []byte, lastRow bool) ([]byte, error) {
	clipped := false
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		chunk, err := reader.ReadSlice('\n')
		if err == nil || err == io.EOF {
			chunk = bytes.TrimSuffix(chunk, []byte("\n"))
		}
		remaining := cap(row) - len(row)
		clipped = clipped || len(chunk) > remaining
		row = append(row, chunk[:min(len(chunk), remaining)]...)
		if err != bufio.ErrBufferFull {
			// CR and LF can arrive in different chunks.
			if !clipped {
				row = bytes.TrimSuffix(row, []byte("\r"))
			}
			return row, err
		}
		if lastRow && len(row) == cap(row) {
			return row, nil
		}
	}
}

func openSearchFile(ctx context.Context, path string) (*os.File, error) {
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
	stat, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	if !stat.Mode().IsRegular() {
		f.Close()
		return nil, fmt.Errorf("%s: %s", path, NonRegular)
	}
	return f, nil
}

func readSearchText(ctx context.Context, path string) ([]byte, error) {
	f, err := openSearchFile(ctx, path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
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
