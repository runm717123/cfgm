//go:build linux

package release_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

func TestQADefaultBranchGuard(t *testing.T) {
	guard := qaWorkflowStep(t, "qa", "ref")
	for _, tc := range []struct{ ref, want string }{
		{"refs/heads/master", "allowed=true\n"},
		{"refs/heads/Master", ""},
		{"refs/tags/master", ""},
	} {
		t.Run(tc.ref, func(t *testing.T) {
			output := filepath.Join(t.TempDir(), "output")
			if err := os.WriteFile(output, nil, 0600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("bash", "--noprofile", "--norc", "-eo", "pipefail", "-c", guard)
			cmd.Env = []string{"DEFAULT_BRANCH=master", "GITHUB_REF=" + tc.ref, "GITHUB_OUTPUT=" + output}
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("branch guard: %v\n%s", err, out)
			}
			got, err := os.ReadFile(output)
			if err != nil || string(got) != tc.want {
				t.Fatalf("branch guard output = %q, want %q (read error: %v)", got, tc.want, err)
			}
		})
	}
}

func TestQAIssuePublication(t *testing.T) {
	publish := qaWorkflowStep(t, "publish", "publish-issue")
	for _, tc := range []struct {
		name, result, tests, vet, author, verdict string
	}{
		{"pass", "success", "success", "success", "cfgm-qa[bot]", "Passed"},
		{"test failure", "failure", "failure", "success", "cfgm-qa[bot]", "Failed"},
		{"setup failure", "failure", "skipped", "skipped", "cfgm-qa[bot]", "Incomplete"},
		{"unexpected author", "success", "success", "success", "some-user", "Passed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			// Exercise the workflow's actual shell step, substituting only the GitHub API boundary.
			const gh = `#!/usr/bin/env bash
set -eu
[[ "$GH_TOKEN" == fake-installation-token ]]
case "$*" in
  'api --method POST repos/example/cfgm/issues '*)
    printf '%s\n' "$@" > "$POST_ARGS"
    printf '42\n'
    ;;
  'api --method GET repos/example/cfgm/issues/42 --jq .user.login')
    printf '%s\n' "$ISSUE_AUTHOR"
    ;;
  *) exit 2 ;;
esac
`
			if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(gh), 0700); err != nil {
				t.Fatal(err)
			}
			argsFile := filepath.Join(dir, "post")
			summaryFile := filepath.Join(dir, "summary")
			const runURL = "https://github.com/example/cfgm/actions/runs/123/attempts/2"
			const commit = "0123456789abcdef0123456789abcdef01234567"
			cmd := exec.Command("bash", "--noprofile", "--norc", "-eo", "pipefail", "-c", publish)
			cmd.Env = []string{
				"PATH=" + dir + string(os.PathListSeparator) + os.Getenv("PATH"),
				"GH_TOKEN=fake-installation-token", "APP_SLUG=cfgm-qa", "ISSUE_AUTHOR=" + tc.author,
				"GITHUB_REPOSITORY=example/cfgm", "GITHUB_SERVER_URL=https://github.com",
				"GITHUB_RUN_ID=123", "GITHUB_RUN_ATTEMPT=2", "GITHUB_SHA=" + commit,
				"GITHUB_STEP_SUMMARY=" + summaryFile, "POST_ARGS=" + argsFile,
				"QA_RESULT=" + tc.result, "QA_TESTS=" + tc.tests, "QA_VET=" + tc.vet,
			}
			out, err := cmd.CombinedOutput()
			if tc.name == "unexpected author" {
				if err == nil || !strings.Contains(string(out), "unexpected author") {
					t.Fatalf("expected author verification to fail: %v\n%s", err, out)
				}
				if _, err := os.Stat(summaryFile); !os.IsNotExist(err) {
					t.Fatalf("unverified issue was reported as published: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("publish: %v\n%s", err, out)
			}
			post, err := os.ReadFile(argsFile)
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{"title=cfgm QA: " + tc.verdict, "body=", runURL, commit, "Tests: " + tc.tests, "Vet: " + tc.vet} {
				if !strings.Contains(string(post), want) {
					t.Errorf("issue request missing %q:\n%s", want, post)
				}
			}
			summary, err := os.ReadFile(summaryFile)
			if err != nil || !strings.Contains(string(summary), "https://github.com/example/cfgm/issues/42") {
				t.Fatalf("verified issue missing from summary: %v\n%s", err, summary)
			}
		})
	}
}

func qaWorkflowStep(t *testing.T, job, id string) string {
	t.Helper()
	data, err := os.ReadFile("../.github/workflows/qa.yml")
	if err != nil {
		t.Fatal(err)
	}
	var workflow struct {
		Jobs map[string]struct {
			Steps []struct {
				ID  string
				Run string
			}
		}
	}
	if err := yaml.Unmarshal(data, &workflow); err != nil {
		t.Fatal(err)
	}
	for _, step := range workflow.Jobs[job].Steps {
		if step.ID == id && step.Run != "" {
			return step.Run
		}
	}
	t.Fatalf("missing command for %s/%s in the QA workflow", job, id)
	return ""
}
