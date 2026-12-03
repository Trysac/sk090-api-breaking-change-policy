package apibreakingchangepolicy_test

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func readText(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(b)
}

func TestReadmeSections(t *testing.T) {
	text := readText(t, "README.md")
	for _, h := range []string{"## Install", "## Usage", "## Exit codes"} {
		if !strings.Contains(text, h) {
			t.Errorf("README.md lacks %q", h)
		}
	}
	if n := strings.Count(text, "\n"); n > 70 {
		t.Errorf("README.md has %d lines, want at most 70", n)
	}
}

func TestDocsExist(t *testing.T) {
	for _, p := range []string{"docs/usage.md", "docs/rules.md"} {
		if len(readText(t, p)) == 0 {
			t.Errorf("%s is empty", p)
		}
	}
}

func TestSkillFrontmatter(t *testing.T) {
	text := readText(t, "skill/api-breaking-change-policy/SKILL.md")
	if !strings.HasPrefix(text, "---\n") {
		t.Fatal("SKILL.md lacks frontmatter")
	}
	if !strings.Contains(text, "name: api-breaking-change-policy") {
		t.Error("SKILL.md lacks name")
	}
	if !strings.Contains(text, "Use when") {
		t.Error("SKILL.md description lacks the Use when clause")
	}
	want := `description: "Classify API contract changes as breaking, risky or safe and define a deprecation and versioning policy. Reads a change list or OpenAPI snippets; outputs a policy and per-change verdicts. Use when an API contract changes or a deprecation and versioning policy is needed."` + "\n"
	if !strings.Contains(text, want) {
		t.Error("SKILL.md description is not the verbatim SKILL DESCRIPTION")
	}
}

func runR01(t *testing.T, args ...string) (int, string) {
	t.Helper()
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh not available")
	}
	cmd := exec.Command("sh", append([]string{"skill/api-breaking-change-policy/scripts/r01.sh"}, args...)...)
	out, err := cmd.Output()
	if err == nil {
		return 0, string(out)
	}
	var ee *exec.ExitError
	if !errors.As(err, &ee) {
		t.Fatalf("run r01.sh: %v", err)
	}
	return ee.ExitCode(), string(out)
}

func TestLiteScriptR01(t *testing.T) {
	code, out := runR01(t, "testdata/r01_positive.json")
	if code != 1 || !strings.Contains(out, "testdata/r01_positive.json:") || !strings.Contains(out, ": SK090-R01 ") {
		t.Errorf("positive: exit %d output %q", code, out)
	}
	if code, out := runR01(t, "testdata/r01_negative.json"); code != 0 || out != "" {
		t.Errorf("negative: exit %d output %q", code, out)
	}
	if code, _ := runR01(t, "testdata/does_not_exist.json"); code != 2 {
		t.Errorf("missing file: exit %d, want 2", code)
	}
	if code, _ := runR01(t); code != 2 {
		t.Errorf("no args: exit %d, want 2", code)
	}
}

func TestLiteSkillDoesNotReferencePaidPack(t *testing.T) {
	text := readText(t, "skill/api-breaking-change-policy/SKILL.md")
	for _, s := range []string{"pro/api-breaking-change-policy/", "templates/report.md", "pro/listing.md"} {
		if strings.Contains(text, s) {
			t.Errorf("lite SKILL.md mentions %q", s)
		}
	}
}
