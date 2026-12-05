package environment

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func shellTestCommand(executable, shell, script string) *exec.Cmd {
	args := []string{"-c", script}
	if shell == "bash" {
		args = append([]string{"--noprofile", "--norc"}, args...)
	} else if shell == "fish" {
		args = append([]string{"--no-config"}, args...)
	} else {
		args = append([]string{"-f"}, args...)
	}
	return exec.Command(executable, args...)
}

func TestShellScriptsPreserveLiteralValues(t *testing.T) {
	value := " leading 'quote' \"double\" \\ slash\nline\t\r$HOME $(touch SHOULD_NOT_EXIST) `touch SHOULD_NOT_EXIST` 配置\n\n"
	empty := ""
	for _, shell := range []string{"bash", "zsh", "fish"} {
		t.Run(shell, func(t *testing.T) {
			executable, err := exec.LookPath(shell)
			if err != nil {
				t.Skip(shell + " is unavailable")
			}
			dir := t.TempDir()
			script, err := Render(shell, map[string]*string{"CFGM_VALUE": &value, "CFGM_EMPTY": &empty, "CFGM_DELETE": nil})
			if err != nil {
				t.Fatal(err)
			}
			env, _ := exec.LookPath("env")
			cmd := shellTestCommand(executable, shell, script+"\ncommand "+quote(shell, env)+" -0")
			cmd.Dir = dir
			cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + dir, "CFGM_DELETE=remove"}
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("script: %v\n%s\n%s", err, script, output)
			}
			values := map[string]string{}
			for _, entry := range strings.Split(string(output), "\x00") {
				if name, value, ok := strings.Cut(entry, "="); ok {
					values[name] = value
				}
			}
			if values["CFGM_VALUE"] != value {
				t.Fatalf("value = %q, want %q", values["CFGM_VALUE"], value)
			}
			if v, ok := values["CFGM_EMPTY"]; !ok || v != "" {
				t.Fatal("empty value was not exported")
			}
			if _, ok := values["CFGM_DELETE"]; ok {
				t.Fatal("deleted variable is still exported")
			}
			if _, err := os.Stat(filepath.Join(dir, "SHOULD_NOT_EXIST")); !os.IsNotExist(err) {
				t.Fatal("shell interpreted a value as code")
			}
		})
	}
}

func TestShellRejectsUnsupportedShellAndInvalidNames(t *testing.T) {
	if _, err := ShellInit("powershell", "cfgm"); err == nil {
		t.Fatal("accepted unsupported shell")
	}
	if _, err := Render("bash", map[string]*string{"A;echo bad": nil}); err == nil {
		t.Fatal("emitted an invalid variable name")
	}
	if _, err := Render("sh", nil); err == nil {
		t.Fatal("rendered unsupported shell")
	}
}

func TestShellWrapperAppliesOnlySuccessfulRunsAndPreservesArguments(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		for _, success := range []bool{false, true} {
			t.Run(shell+"/success="+map[bool]string{true: "true", false: "false"}[success], func(t *testing.T) {
				executable, err := exec.LookPath(shell)
				if err != nil {
					t.Skip(shell + " is unavailable")
				}
				dir := t.TempDir()
				value := "applied ' literally $HOME"
				changes, _ := Render(shell, map[string]*string{"CFGM_WRAPPER": &value})
				user := "persistent"
				persistent, _ := Render(shell, map[string]*string{"CFGM_USER": &user})
				status := "exit 7"
				if success {
					status = "exit 0"
				}
				stub := "#!/bin/sh\nif [ \"$1\" = env-script ]; then\nprintf '%s' " + quote("bash", persistent) + "\nexit 0\nfi\n" +
					"test \"$1\" = --shell && test \"$2\" = " + shell + " && test \"$3\" = --session-file || exit 20\n" +
					"printf '%s' " + quote("bash", changes) + " > \"$4\"\n" +
					"test \"$5\" = 'argument with spaces' || exit 21\n" + status + "\n"
				os.WriteFile(filepath.Join(dir, "cfgm"), []byte(stub), 0700)
				init, _ := ShellInit(shell, "cfgm")
				invoke := "cfgm 'argument with spaces'\nprintf '%s|%s' \"$CFGM_WRAPPER\" \"$CFGM_USER\"\n"
				cmd := shellTestCommand(executable, shell, init+invoke)
				cmd.Env = []string{"HOME=" + dir, "PATH=" + dir + string(os.PathListSeparator) + os.Getenv("PATH"), "CFGM_WRAPPER=before"}
				output, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("wrapper: %v\n%s", err, output)
				}
				want := "before|persistent"
				if success {
					want = value + "|persistent"
				}
				if string(output) != want {
					t.Fatalf("wrapper output = %q, want %q", output, want)
				}
			})
		}
	}
}

func TestShellWrapperAppliesEditsToBookkeepingNames(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		t.Run(shell, func(t *testing.T) {
			executable, err := exec.LookPath(shell)
			if err != nil {
				t.Skip(shell + " is unavailable")
			}
			dir := t.TempDir()
			tempFiles := filepath.Join(dir, "temp")
			if err := os.Mkdir(tempFiles, 0700); err != nil {
				t.Fatal(err)
			}
			value := "session value"
			changes, err := Render(shell, map[string]*string{
				"cfgm_session_file": &value,
				"cfgm_status":       &value,
			})
			if err != nil {
				t.Fatal(err)
			}
			binary := filepath.Join(dir, "cfgm")
			stub := "#!/bin/sh\n" +
				"if [ \"$1\" = env-script ]; then exit 0; fi\n" +
				"printf '%s' " + quote("bash", changes) + " > \"$4\"\n"
			if err := os.WriteFile(binary, []byte(stub), 0700); err != nil {
				t.Fatal(err)
			}
			init, err := ShellInit(shell, binary)
			if err != nil {
				t.Fatal(err)
			}
			cmd := shellTestCommand(executable, shell, init+
				"\ncfgm && printf '%s|%s' \"$cfgm_session_file\" \"$cfgm_status\"\n")
			cmd.Dir = dir
			cmd.Env = []string{"HOME=" + dir, "TMPDIR=" + tempFiles, "PATH=" + os.Getenv("PATH")}
			output, err := cmd.CombinedOutput()
			if err != nil || string(output) != value+"|"+value {
				t.Fatalf("launching shell did not receive edits: %v, %q", err, output)
			}
			entries, err := os.ReadDir(tempFiles)
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != 0 {
				t.Fatal("wrapper left a temporary file behind", entries)
			}
		})
	}
}
