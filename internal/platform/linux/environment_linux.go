package linux

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

func SystemEnvironment(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ParseEnvironment(f)
}

// ParseEnvironment reads /etc/environment assignments without shell expansion.
func ParseEnvironment(r io.Reader) (map[string]string, error) {
	values := map[string]string{}
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	line := 0
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		text = strings.TrimPrefix(text, "export ")
		name, value, ok := strings.Cut(text, "=")
		name, value = strings.TrimSpace(name), strings.TrimSpace(value)
		if !ok || name == "" || strings.ContainsAny(name, " \t") {
			return values, fmt.Errorf("/etc/environment line %d: expected NAME=value", line)
		}
		if len(value) > 0 && (value[0] == '\'' || value[0] == '"') {
			end := strings.IndexByte(value[1:], value[0])
			if end < 0 || (strings.TrimSpace(value[end+2:]) != "" && !strings.HasPrefix(strings.TrimSpace(value[end+2:]), "#")) {
				return values, fmt.Errorf("/etc/environment line %d: invalid quoted value", line)
			}
			value = value[1 : end+1]
		} else if comment := strings.IndexByte(value, '#'); comment >= 0 {
			value = strings.TrimSpace(value[:comment])
		}
		values[name] = value
	}
	return values, scanner.Err()
}
