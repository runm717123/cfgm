package platform

import (
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

func Resolve(getenv func(string) string) (Roots, error) { return resolveRoots(getenv) }

var directoryVariables = map[string]bool{"HOME": true, "USERPROFILE": true, "XDG_CONFIG_HOME": true, "APPDATA": true, "LOCALAPPDATA": true}
var variableName = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)

// ValidatePath checks the supported, deliberately limited template syntax. It
// never expands shell commands or arbitrary environment variables.
func ValidatePath(filePath string) error { return validatePath(filePath, false) }

// ValidatePathSyntax also accepts an absolute path written for another supported
// system, so a Windows-only list can be stored in a catalog read on Linux/macOS.
// Expand still checks the selected path against the actual native filesystem.
func ValidatePathSyntax(filePath string) error { return validatePath(filePath, true) }

var windowsAbsolute = regexp.MustCompile(`(?i)^(?:[a-z]:[\\/]|\\\\[^\\]+\\[^\\]+)`)

func validatePath(filePath string, allowOtherSystems bool) error {
	pathValue := filePath
	if strings.Contains(pathValue, "$") {
		masked, err := expandVariables(pathValue, func(name string, explicitFallback bool) (string, error) { return filepath.Abs("cfgm-directory") }, true)
		if err != nil {
			return err
		}
		pathValue = masked
	}
	if allowOtherSystems && (path.IsAbs(pathValue) || windowsAbsolute.MatchString(pathValue)) {
		return nil
	}
	if !filepath.IsAbs(pathValue) && !(strings.HasPrefix(pathValue, "~/") && len(pathValue) > 2) {
		return fmt.Errorf("path must be absolute or start with ~/: %q", pathValue)
	}
	return nil
}
func Expand(path string, roots Roots) (string, error) {
	if err := ValidatePath(path); err != nil {
		return "", err
	}
	expanded, err := expandVariables(path, func(name string, explicitFallback bool) (string, error) {
		value := roots.Environment[name]
		if value == "" && !explicitFallback {
			value = roots.DefaultEnvironment[name]
		}
		// Tests and portable callers may supply directories without environment maps.
		if value == "" && !explicitFallback {
			switch name {
			case "HOME", "USERPROFILE":
				value = roots.Home
			case "XDG_CONFIG_HOME":
				value = roots.XDG
			}
		}
		return value, nil
	}, false)
	if err != nil {
		return "", err
	}
	if strings.HasPrefix(expanded, "~/") {
		expanded = filepath.Join(roots.Home, filepath.FromSlash(expanded[2:]))
	}
	expanded = filepath.FromSlash(expanded)
	if !filepath.IsAbs(expanded) {
		return "", fmt.Errorf("path must be absolute or start with ~/: %s", expanded)
	}
	return filepath.Clean(expanded), nil
}
func expandVariables(text string, lookup func(string, bool) (string, error), validateFallback bool) (string, error) {
	var result strings.Builder
	for len(text) > 0 {
		start := strings.IndexByte(text, '$')
		if start < 0 {
			result.WriteString(text)
			break
		}
		result.WriteString(text[:start])
		text = text[start:]
		if !strings.HasPrefix(text, "${") {
			result.WriteByte('$')
			text = text[1:]
			continue
		}
		depth, end := 1, 2
		for end < len(text) && depth > 0 {
			if strings.HasPrefix(text[end:], "${") {
				depth++
				end += 2
				continue
			}
			if text[end] == '}' {
				depth--
			}
			end++
		}
		if depth != 0 {
			return "", fmt.Errorf("unclosed directory variable")
		}
		expression := text[2 : end-1]
		text = text[end:]
		name, fallback, hasFallback := strings.Cut(expression, ":-")
		if !variableName.MatchString(name) || !directoryVariables[name] {
			return "", fmt.Errorf("unknown directory variable %q", name)
		}
		// Validate fallback expressions even when the primary variable is set.
		fallbackValue := ""
		value, err := lookup(name, hasFallback)
		if err != nil {
			return "", err
		}
		if hasFallback && (validateFallback || value == "") {
			fallbackValue, err = expandVariables(fallback, lookup, validateFallback)
			if err != nil {
				return "", err
			}
		}
		if value == "" && hasFallback {
			value = fallbackValue
		}
		if value == "" {
			return "", fmt.Errorf("directory variable %s is unset", name)
		}
		result.WriteString(value)
	}
	return result.String(), nil
}
