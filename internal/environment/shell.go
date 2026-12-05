package environment

import (
	"fmt"
	"sort"
	"strings"
)

func CheckShell(shell string) error {
	if shell != "bash" && shell != "zsh" && shell != "fish" {
		return fmt.Errorf("supported shells: bash, zsh, fish")
	}
	return nil
}

func quote(shell, value string) string {
	if shell == "fish" {
		value = strings.ReplaceAll(value, "\\", "\\\\")
		value = strings.ReplaceAll(value, "'", "\\'")
	} else {
		value = strings.ReplaceAll(value, "'", "'\"'\"'")
	}
	return "'" + value + "'"
}

// Render emits only validated names and literal, shell-quoted values. Values are
// never interpreted as commands, expansions, or lists by the receiving shell.
func Render(shell string, changes map[string]*string) (string, error) {
	if err := CheckShell(shell); err != nil {
		return "", err
	}
	names := make([]string, 0, len(changes))
	for name, value := range changes {
		text := ""
		if value != nil {
			text = *value
		}
		if err := Validate(name, text); err != nil {
			return "", fmt.Errorf("%s: %w", name, err)
		}
		names = append(names, name)
	}
	sort.Strings(names)
	var script strings.Builder
	for _, name := range names {
		value := changes[name]
		if shell == "fish" {
			if value == nil {
				fmt.Fprintf(&script, "set -eg -- %s\n", name)
			} else {
				fmt.Fprintf(&script, "set -gx -- %s %s\n", name, quote(shell, *value))
			}
		} else if value == nil {
			fmt.Fprintf(&script, "unset %s\n", name)
		} else {
			fmt.Fprintf(&script, "export %s=%s\n", name, quote(shell, *value))
		}
	}
	return script.String(), nil
}

// ShellInit prints a wrapper; it never edits the user's shell startup files.
func ShellInit(shell, executable string) (string, error) {
	if err := CheckShell(shell); err != nil {
		return "", err
	}
	if executable == "" || strings.ContainsRune(executable, 0) {
		return "", fmt.Errorf("a cfgm executable is required")
	}
	command := quote(shell, executable)
	if shell == "fish" {
		return fmt.Sprintf(`# Load persistent user variables, then wrap cfgm for session changes.
command %s env-script fish | source
function cfgm
    set -l cfgm_session_file (command mktemp)
    or return 1
    command %s --shell fish --session-file "$cfgm_session_file" $argv
    set -l cfgm_status $status
    if test $cfgm_status -eq 0
        # Open the script, then remove its directory entry before applying edits.
        begin
            command rm -f -- "$cfgm_session_file"; or return 1
            source
        end < "$cfgm_session_file"
        return 0
    end
    command rm -f -- "$cfgm_session_file"
    return $cfgm_status
end
`, command, command), nil
	}
	return fmt.Sprintf(`# Load persistent user variables, then wrap cfgm for session changes.
eval "$(command %s env-script %s)"
cfgm() {
    # Positional parameters cannot be shadowed by exported variables.
    set -- "$(command mktemp)" "$@"
    [ -n "$1" ] || return 1
    if command %s --shell %s --session-file "$1" "${@:2}"; then
        # The open descriptor remains readable after removing the file.
        {
            command rm -f -- "$1" || return 1
            . /dev/fd/3
        } 3< "$1"
        return 0
    else
        set -- "$1" "$?"
        command rm -f -- "$1"
        return "$2"
    fi
}
`, command, shell, command, shell), nil
}

// ShellSetupBlock initializes the exact executable selected during setup.
func ShellSetupBlock(shell, executable string) (string, error) {
	if _, err := ShellInit(shell, executable); err != nil {
		return "", err
	}
	command := quote(shell, executable)
	line := fmt.Sprintf("eval \"$(command %s shell-init %s)\"", command, shell)
	if shell == "fish" {
		line = fmt.Sprintf("command %s shell-init fish | source", command)
	}
	return "# >>> cfgm shell integration >>>\n" + line + "\n# <<< cfgm shell integration <<<\n", nil
}
