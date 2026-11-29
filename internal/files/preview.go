package files

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/alecthomas/chroma/v2/formatters"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
)

const PageBytes = 32 * 1024
const binaryPreviewMessage = "Binary configuration file — text preview unavailable."

type Page struct {
	Plain, Styled string
	Offset        int64
	FirstLine     int
	More          bool
	Status        Status
}

// Safe renders file-supplied control characters literally before adding styles.
func Safe(text string) string {
	var b strings.Builder
	for _, r := range strings.ToValidUTF8(text, "�") {
		switch {
		case r == '\n':
			b.WriteRune(r)
		case r == '\t':
			b.WriteString("    ")
		case unicode.IsControl(r) || unicode.In(r, unicode.Cf):
			fmt.Fprintf(&b, "\\x%02x", r)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
func Preview(path, appID string, page int) Page {
	access := Inspect(path)
	result := Page{Status: access.Status, Offset: int64(max(0, page)) * PageBytes}
	if access.Status != Available {
		return result
	}
	f, err := os.Open(access.Target)
	if err != nil {
		result.Status = Inaccessible
		return result
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		result.Status = NonRegular
		return result
	}
	buf := make([]byte, PageBytes+1)
	n, err := f.ReadAt(buf, result.Offset)
	if err != nil && err != io.EOF {
		result.Status = Inaccessible
		return result
	}
	if bytes.HasPrefix(buf[:n], []byte("bplist00")) {
		result.Plain = binaryPreviewMessage
		result.Styled = result.Plain
		return result
	}
	result.More = n > PageBytes
	n = min(n, PageBytes)
	result.Plain = Safe(string(buf[:n]))
	result.Styled = result.Plain
	lexer := ""
	switch strings.ToLower(filepath.Ext(path)) {
	case ".toml":
		lexer = "toml"
	case ".json":
		lexer = "json"
	case ".fish":
		lexer = "fish"
	case ".lua":
		lexer = "lua"
	default:
		if appID == "git" {
			lexer = "ini"
		}
	}
	if lexer != "" {
		l := lexers.Get(lexer)
		if l != nil {
			if tokens, err := l.Tokenise(nil, result.Plain); err == nil {
				var b bytes.Buffer
				if err = formatters.TTY16m.Format(&b, styles.Get("monokai"), tokens); err == nil {
					result.Styled = b.String()
				}
			}
		}
	}
	return result
}
