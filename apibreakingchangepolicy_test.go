package apibreakingchangepolicy_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Trysac/sk090-api-breaking-change-policy"
)

func runCLI(args ...string) (int, string, string) {
	var out, errOut bytes.Buffer
	code := apibreakingchangepolicy.Run(args, &out, &errOut, os.ReadFile)
	return code, out.String(), errOut.String()
}

func fixture(name string) string {
	return filepath.Join("testdata", name)
}

func classify(t *testing.T, text string) apibreakingchangepolicy.Report {
	t.Helper()
	changes, err := apibreakingchangepolicy.ParseChanges([]byte(text))
	if err != nil {
		t.Fatalf("ParseChanges: %v", err)
	}
	return apibreakingchangepolicy.Classify(changes, apibreakingchangepolicy.DefaultPolicy())
}

func ruleIDs(report apibreakingchangepolicy.Report) []string {
	ids := []string{}
	for _, f := range report.Findings {
		ids = append(ids, f.Rule)
	}
	return ids
}

func fakeReader(files map[string]string) func(string) ([]byte, error) {
	return func(name string) ([]byte, error) {
		text, ok := files[name]
		if !ok {
			return nil, errors.New("missing")
		}
		return []byte(text), nil
	}
}

var fixtureCases = []struct {
	file  string
	exit  int
	rules []string
}{
	{"r01_positive.json", 1, []string{"SK090-R01"}},
	{"r01_negative.json", 0, nil},
	{"r02_positive.md", 1, []string{"SK090-R02"}},
	{"r02_negative.md", 0, nil},
	{"r03_positive.json", 1, []string{"SK090-R03"}},
	{"r03_negative.json", 0, nil},
	{"r04_positive.md", 1, []string{"SK090-R04"}},
	{"r04_negative.md", 0, nil},
	{"r05_positive.json", 1, []string{"SK090-R01", "SK090-R05"}},
	{"r05_negative.json", 1, []string{"SK090-R01"}},
	{"r06_positive.md", 1, []string{"SK090-R06"}},
	{"r06_negative.md", 0, nil},
	{"empty.json", 0, nil},
	{"malformed.json", 2, nil},
	{"malformed.md", 2, nil},
}

func TestFixturesEndToEnd(t *testing.T) {
	for _, tc := range fixtureCases {
		t.Run(tc.file, func(t *testing.T) {
			code, out, errOut := runCLI("classify", fixture(tc.file), "--format", "json")
			if code != tc.exit {
				t.Fatalf("exit = %d, want %d (stderr %q)", code, tc.exit, errOut)
			}
			if tc.exit == 2 {
				if out != "" || !strings.HasPrefix(errOut, "api-policy: ") {
					t.Fatalf("unexpected output %q / %q", out, errOut)
				}
				return
			}
			var report apibreakingchangepolicy.Report
			if err := json.Unmarshal([]byte(out), &report); err != nil {
				t.Fatalf("invalid JSON output: %v", err)
			}
			got := strings.Join(ruleIDs(report), ",")
			want := strings.Join(tc.rules, ",")
			if got != want {
				t.Fatalf("rules = %q, want %q", got, want)
			}
		})
	}
}

var unitCases = []struct {
	name  string
	input string
	rules string
}{
	{"R01 positive: removed field", `[{"kind":"remove_field","target":"a","new_version":true}]`, "SK090-R01"},
	{"R01 positive: removed endpoint", `[{"kind":"remove_endpoint","target":"a","new_version":true}]`, "SK090-R01"},
	{"R01 positive: removed enum value", `[{"kind":"remove_enum_value","target":"a","new_version":true}]`, "SK090-R01"},
	{"R01 negative: new optional field", `[{"kind":"add_optional_field","target":"a"}]`, ""},
	{"R02 positive", `[{"kind":"optional_to_required","target":"a","new_version":true}]`, "SK090-R02"},
	{"R02 negative", `[{"kind":"required_to_optional","target":"a"}]`, ""},
	{"R03 positive: integer to string", `[{"kind":"type_change","target":"a","from":"integer","to":"string","new_version":true}]`, "SK090-R03"},
	{"R03 positive: format", `[{"kind":"format_change","target":"a","from":"int32","to":"int64","new_version":true}]`, "SK090-R03"},
	{"R03 negative: same type", `[{"kind":"type_change","target":"a","from":"string","to":"string"}]`, ""},
	{"R04 positive", `[{"kind":"tighten_validation","target":"a"}]`, "SK090-R04"},
	{"R04 negative", `[{"kind":"loosen_validation","target":"a"}]`, ""},
	{"R05 positive", `[{"kind":"remove_field","target":"a"}]`, "SK090-R01,SK090-R05"},
	{"R05 negative: deprecation plan", `[{"kind":"remove_field","target":"a","deprecation_plan":true}]`, "SK090-R01"},
	{"R05 negative: new version", `[{"kind":"optional_to_required","target":"a","new_version":true}]`, "SK090-R02"},
	{"R06 positive", `[{"kind":"deprecate","target":"a"}]`, "SK090-R06"},
	{"R06 negative: Sunset header", `[{"kind":"deprecate","target":"a","sunset_header":true}]`, ""},
	{"R06 negative: retirement date", `[{"kind":"deprecate","target":"a","retirement_date":"2030-01-31"}]`, ""},
	{"safe kinds", `[{"kind":"add_endpoint","target":"a"},{"kind":"add_enum_value","target":"b"}]`, ""},
}

func TestRuleCases(t *testing.T) {
	for _, tc := range unitCases {
		t.Run(tc.name, func(t *testing.T) {
			got := strings.Join(ruleIDs(classify(t, tc.input)), ",")
			if got != tc.rules {
				t.Fatalf("rules = %q, want %q", got, tc.rules)
			}
		})
	}
}

func TestRulesListsEverySK090Rule(t *testing.T) {
	rules := apibreakingchangepolicy.Rules()
	want := []string{"SK090-R01", "SK090-R02", "SK090-R03", "SK090-R04", "SK090-R05", "SK090-R06"}
	if len(rules) != len(want) {
		t.Fatalf("got %d rules, want %d", len(rules), len(want))
	}
	for i, id := range want {
		if rules[i].ID != id {
			t.Fatalf("rule %d = %s, want %s", i, rules[i].ID, id)
		}
	}
}

func TestSeverities(t *testing.T) {
	report := classify(t, "- tighten_validation | a\n- remove_field | b\n")
	if report.Findings[0].Severity != apibreakingchangepolicy.SeverityWarning {
		t.Fatalf("R04 severity = %s", report.Findings[0].Severity)
	}
	if report.Findings[1].Severity != apibreakingchangepolicy.SeverityError {
		t.Fatalf("R01 severity = %s", report.Findings[1].Severity)
	}
}

func TestVerdictsAndStrategies(t *testing.T) {
	input := `- remove_field | a | new_version=true
- remove_endpoint | b | deprecation_plan=true
- remove_enum_value | c
- tighten_validation | d
- add_optional_field | e
- deprecate | f | retirement_date=2030-01-31 sunset_header=true
`
	report := classify(t, input)
	wantVerdicts := []string{"breaking", "breaking", "breaking", "risky", "safe", "safe"}
	wantStrategies := []string{"new-version", "deprecation-period", "undecided: publish a new version or plan a deprecation", "announce-and-monitor", "additive", "deprecation-period"}
	if len(report.Verdicts) != len(wantVerdicts) {
		t.Fatalf("got %d verdicts", len(report.Verdicts))
	}
	for i, v := range report.Verdicts {
		if string(v.Verdict) != wantVerdicts[i] || v.Strategy != wantStrategies[i] {
			t.Fatalf("verdict %d = %s / %s", i, v.Verdict, v.Strategy)
		}
	}
	s := report.Summary
	if s.Changes != 6 || s.Breaking != 3 || s.Risky != 1 || s.Safe != 2 || s.Findings != 5 {
		t.Fatalf("summary = %+v", s)
	}
	if len(report.Notices) != 3 {
		t.Fatalf("notices = %v", report.Notices)
	}
	if !strings.Contains(report.Notices[0], "publish the new url-versioned API") {
		t.Fatalf("notice 0 = %q", report.Notices[0])
	}
	last := report.Notices[2]
	if !strings.Contains(last, "no earlier than 180 days") || !strings.Contains(last, "2030-01-31") || !strings.Contains(last, "Sunset header") {
		t.Fatalf("notice 2 = %q", last)
	}
}

func TestKindsAllParseAndClassify(t *testing.T) {
	want := map[string]string{"remove_field": "breaking", "remove_endpoint": "breaking", "remove_enum_value": "breaking", "optional_to_required": "breaking", "type_change": "breaking", "format_change": "breaking", "tighten_validation": "risky", "add_optional_field": "safe", "add_endpoint": "safe", "add_enum_value": "safe", "required_to_optional": "safe", "loosen_validation": "safe", "deprecate": "safe"}
	kinds := apibreakingchangepolicy.Kinds()
	if len(kinds) != len(want) {
		t.Fatalf("got %d kinds, want %d", len(kinds), len(want))
	}
	for _, kind := range kinds {
		input := fmt.Sprintf(`[{"kind":%q,"target":"t","from":"a","to":"b","new_version":true,"sunset_header":true}]`, kind)
		report := classify(t, input)
		if got := string(report.Verdicts[0].Verdict); got != want[kind] {
			t.Fatalf("%s verdict = %s, want %s", kind, got, want[kind])
		}
	}
}

func TestClassifyDefaultsIDAndPolicy(t *testing.T) {
	changes := []apibreakingchangepolicy.Change{{Kind: "deprecate", Target: "a", RetirementDate: "2030-01-31"}}
	policy := apibreakingchangepolicy.Policy{MinDeprecationDays: 90, Versioning: "header", RequireSunsetHeader: true}
	report := apibreakingchangepolicy.Classify(changes, policy)
	if report.Verdicts[0].ID != "change-1" {
		t.Fatalf("id = %q", report.Verdicts[0].ID)
	}
	if len(report.Findings) != 1 || !strings.Contains(report.Findings[0].Message, "requires a Sunset header") {
		t.Fatalf("findings = %+v", report.Findings)
	}
	if report.ExitCode() != 1 {
		t.Fatalf("exit = %d", report.ExitCode())
	}
}

func TestParseChangesFormats(t *testing.T) {
	md := "\ufeff# Changes\r\n\r\n```\r\n- remove_field | skipped\r\n```\r\n* add_endpoint | GET /a | id=x\r\n- tighten_validation | POST /b\r\n"
	changes, err := apibreakingchangepolicy.ParseChanges([]byte(md))
	if err != nil || len(changes) != 2 {
		t.Fatalf("markdown: %v %v", changes, err)
	}
	if changes[0].ID != "x" || changes[1].ID != "change-2" || changes[1].Target != "POST /b" {
		t.Fatalf("markdown changes = %+v", changes)
	}
	for _, blank := range []string{"", " \n\t", "# Changes\n", "{}", "[]", `{"changes":[]}`} {
		got, blankErr := apibreakingchangepolicy.ParseChanges([]byte(blank))
		if blankErr != nil || len(got) != 0 || got == nil {
			t.Fatalf("blank %q: %v %v", blank, got, blankErr)
		}
	}
	array, err := apibreakingchangepolicy.ParseChanges([]byte(`[{"kind":"add_endpoint","target":" GET /a "}]`))
	if err != nil || array[0].Target != "GET /a" || array[0].ID != "change-1" {
		t.Fatalf("array: %+v %v", array, err)
	}
	object, err := apibreakingchangepolicy.ParseChanges([]byte(`{"changes":[{"kind":"deprecate","target":"a","retirement_date":"2030-01-31"}]}`))
	if err != nil || len(object) != 1 {
		t.Fatalf("object: %+v %v", object, err)
	}
}

var parseErrors = []struct {
	name  string
	input string
}{
	{"truncated JSON", `{"changes": [`},
	{"truncated array", `[{"kind"`},
	{"unknown JSON field", `[{"kind":"remove_field","target":"a","bogus":1}]`},
	{"trailing data", `[] []`},
	{"wrong JSON type", `[{"kind":1}]`},
	{"unknown kind", `[{"kind":"explode","target":"a"}]`},
	{"missing target", `[{"kind":"remove_field"}]`},
	{"type change without from", `[{"kind":"type_change","target":"a"}]`},
	{"bad date", `[{"kind":"deprecate","target":"a","retirement_date":"31/01/2030"}]`},
	{"long field", `[{"kind":"remove_field","target":"` + strings.Repeat("x", 201) + `"}]`},
	{"prose only", "hello world"},
	{"unclosed fence", "# T\n```\n- remove_field | a\n"},
	{"bullet without target", "- remove_field"},
	{"too many parts", "- remove_field | a | id=x | extra"},
	{"attribute without equals", "- remove_field | a | oops"},
	{"empty attribute value", "- remove_field | a | id="},
	{"unknown attribute", "- remove_field | a | bogus=1"},
	{"bad boolean", "- remove_field | a | new_version=yes"},
	{"markdown unknown kind", "- explode | a"},
	{"markdown impossible date", "- deprecate | a | retirement_date=2030-02-30"},
	{"invalid UTF-8", "\xff\xfe"},
}

func TestParseChangesErrors(t *testing.T) {
	for _, tc := range parseErrors {
		t.Run(tc.name, func(t *testing.T) {
			_, err := apibreakingchangepolicy.ParseChanges([]byte(tc.input))
			var apiErr *apibreakingchangepolicy.Error
			if !errors.As(err, &apiErr) {
				t.Fatalf("error = %v, want *Error", err)
			}
			if apiErr.Code != apibreakingchangepolicy.CodeMalformed {
				t.Fatalf("code = %s", apiErr.Code)
			}
		})
	}
}

func TestParseChangesLimits(t *testing.T) {
	_, err := apibreakingchangepolicy.ParseChanges(bytes.Repeat([]byte("a"), apibreakingchangepolicy.MaxInputBytes+1))
	var apiErr *apibreakingchangepolicy.Error
	if !errors.As(err, &apiErr) || apiErr.Code != apibreakingchangepolicy.CodeInputTooLarge {
		t.Fatalf("oversized input: %v", err)
	}
	item := `{"kind":"add_endpoint","target":"a"}`
	tooMany := "[" + strings.Repeat(item+",", apibreakingchangepolicy.MaxChanges) + item + "]"
	_, err = apibreakingchangepolicy.ParseChanges([]byte(tooMany))
	if !errors.As(err, &apiErr) || apiErr.Code != apibreakingchangepolicy.CodeMalformed {
		t.Fatalf("too many JSON changes: %v", err)
	}
	bullets := strings.Repeat("- add_endpoint | GET /a\n", apibreakingchangepolicy.MaxChanges+1)
	_, err = apibreakingchangepolicy.ParseChanges([]byte(bullets))
	if !errors.As(err, &apiErr) || apiErr.Code != apibreakingchangepolicy.CodeMalformed {
		t.Fatalf("too many Markdown changes: %v", err)
	}
}

func TestErrorShape(t *testing.T) {
	longKind := strings.Repeat("k", 150)
	_, err := apibreakingchangepolicy.ParseChanges([]byte(`[{"kind":"` + longKind + `","target":"a"}]`))
	var apiErr *apibreakingchangepolicy.Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %v", err)
	}
	if len(apiErr.Message) > 200 || strings.Contains(apiErr.Message, longKind) {
		t.Fatalf("message too long or leaks input: %q", apiErr.Message)
	}
	if !strings.HasPrefix(err.Error(), "apibreakingchangepolicy: malformed_input: ") {
		t.Fatalf("Error() = %q", err.Error())
	}
}

func TestParsePolicy(t *testing.T) {
	policy, err := apibreakingchangepolicy.ParsePolicy([]byte("---\n# comment\nmin_deprecation_days: 90 # three months\nversioning: \"header\"\nrequire_sunset_header: true\n"))
	want := apibreakingchangepolicy.Policy{MinDeprecationDays: 90, Versioning: "header", RequireSunsetHeader: true}
	if err != nil || policy != want {
		t.Fatalf("policy = %+v, %v", policy, err)
	}
	quoted, err := apibreakingchangepolicy.ParsePolicy([]byte("versioning: 'date'"))
	if err != nil || quoted.Versioning != "date" || quoted.MinDeprecationDays != 180 {
		t.Fatalf("quoted policy = %+v, %v", quoted, err)
	}
	defaults, err := apibreakingchangepolicy.ParsePolicy(nil)
	if err != nil || defaults != apibreakingchangepolicy.DefaultPolicy() {
		t.Fatalf("defaults = %+v, %v", defaults, err)
	}
}

var policyErrors = []struct {
	name  string
	input string
}{
	{"not a mapping", "just text"},
	{"unknown key", "unknown_key: 1"},
	{"duplicate key", "versioning: url\nversioning: header"},
	{"bad days", "min_deprecation_days: abc"},
	{"days too small", "min_deprecation_days: 0"},
	{"days too large", "min_deprecation_days: 3651"},
	{"bad versioning", "versioning: calendar"},
	{"bad boolean", "require_sunset_header: maybe"},
	{"invalid UTF-8", "versioning: \xff"},
	{"too large", strings.Repeat("#", apibreakingchangepolicy.MaxPolicyBytes+1)},
}

func TestParsePolicyErrors(t *testing.T) {
	for _, tc := range policyErrors {
		t.Run(tc.name, func(t *testing.T) {
			_, err := apibreakingchangepolicy.ParsePolicy([]byte(tc.input))
			var apiErr *apibreakingchangepolicy.Error
			if !errors.As(err, &apiErr) || apiErr.Code != apibreakingchangepolicy.CodeInvalidPolicy {
				t.Fatalf("error = %v", err)
			}
		})
	}
}

const wantMarkdown = `# API change policy report

Changes: 1 (breaking 1, risky 0, safe 0). Findings: 2.

## Verdicts

| # | Id | Kind | Target | Verdict | Strategy |
|---|----|------|--------|---------|----------|
| 1 | change-1 | remove_field | GET /users/{id}#email | breaking | undecided: publish a new version or plan a deprecation |

## Findings

- SK090-R01 (error) change 1, change-1: remove_field removes GET /users/{id}#email, which clients may rely on
- SK090-R05 (error) change 1, change-1: breaking change has neither a new API version nor a deprecation plan

## Policy

- Minimum deprecation period: 180 days
- Versioning scheme: url
- Sunset header required: no

## Deprecation schedule and notices

None.
`

func TestFormats(t *testing.T) {
	read := fakeReader(map[string]string{"changes.md": "- remove_field | GET /users/{id}#email\n"})
	t.Run("--format md", func(t *testing.T) {
		var out, errOut bytes.Buffer
		code := apibreakingchangepolicy.Run([]string{"classify", "changes.md", "--format", "md"}, &out, &errOut, read)
		if code != 1 || errOut.Len() != 0 {
			t.Fatalf("exit = %d, stderr %q", code, errOut.String())
		}
		if out.String() != wantMarkdown {
			t.Fatalf("markdown mismatch:\n%s", out.String())
		}
	})
	t.Run("--format json", func(t *testing.T) {
		var out, errOut bytes.Buffer
		code := apibreakingchangepolicy.Run([]string{"classify", "changes.md", "--format", "json"}, &out, &errOut, read)
		if code != 1 {
			t.Fatalf("exit = %d", code)
		}
		var report apibreakingchangepolicy.Report
		if err := json.Unmarshal(out.Bytes(), &report); err != nil {
			t.Fatalf("invalid JSON: %v", err)
		}
		if report.Tool != "api-policy" || report.Summary.Breaking != 1 || len(report.Findings) != 2 {
			t.Fatalf("report = %+v", report)
		}
		if !strings.HasSuffix(out.String(), "}\n") {
			t.Fatalf("missing trailing newline")
		}
	})
}

func TestEmptyReportRendering(t *testing.T) {
	report := classify(t, "")
	data, err := report.JSON()
	if err != nil || !strings.Contains(string(data), `"findings": []`) || !strings.Contains(string(data), `"verdicts": []`) {
		t.Fatalf("JSON = %s, %v", data, err)
	}
	md := report.Markdown()
	if !strings.Contains(md, "## Verdicts\n\nNone.\n\n## Findings\n\nNone.\n\n") {
		t.Fatalf("markdown = %q", md)
	}
	if report.ExitCode() != 0 {
		t.Fatalf("exit = %d", report.ExitCode())
	}
}

func TestMarkdownEscapesCells(t *testing.T) {
	report := classify(t, `[{"kind":"remove_field","target":"a|b\nc","new_version":true}]`)
	md := report.Markdown()
	if !strings.Contains(md, `| a\|b c |`) {
		t.Fatalf("cell not escaped: %q", md)
	}
	for _, line := range strings.Split(md, "\n") {
		if strings.HasPrefix(line, "|") && strings.Contains(line, "a|b") {
			t.Fatalf("raw pipe leaked in table row: %q", line)
		}
	}
}

func TestOutputIsByteIdenticalAcrossRuns(t *testing.T) {
	for _, format := range []string{"json", "md"} {
		code1, out1, _ := runCLI("classify", fixture("mixed.md"), "--format", format)
		code2, out2, _ := runCLI("classify", fixture("mixed.md"), "--format", format)
		if code1 != 1 || code2 != 1 {
			t.Fatalf("exit codes = %d, %d", code1, code2)
		}
		if out1 != out2 || out1 == "" {
			t.Fatalf("%s output differs between runs", format)
		}
	}
}

func TestMixedFixtureFindsEveryRule(t *testing.T) {
	_, out, _ := runCLI("classify", fixture("mixed.md"))
	var report apibreakingchangepolicy.Report
	if err := json.Unmarshal([]byte(out), &report); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	got := strings.Join(ruleIDs(report), ",")
	want := "SK090-R01,SK090-R02,SK090-R05,SK090-R03,SK090-R05,SK090-R04,SK090-R06"
	if got != want {
		t.Fatalf("rules = %q, want %q", got, want)
	}
}

var usageCases = [][]string{
	{},
	{"unknown"},
	{"classify"},
	{"classify", "a.json", "b.json"},
	{"classify", "a.json", "--bogus"},
	{"classify", "a.json", "--format"},
	{"classify", "a.json", "--policy"},
	{"classify", "a.json", "--format", "xml"},
}

func TestUsageErrorsExitTwo(t *testing.T) {
	for _, args := range usageCases {
		code, out, errOut := runCLI(args...)
		if code != 2 || out != "" {
			t.Fatalf("args %q: exit %d, stdout %q", args, code, out)
		}
		if !strings.HasPrefix(errOut, "api-policy: ") || !strings.Contains(errOut, "usage: api-policy classify") {
			t.Fatalf("args %q: stderr %q", args, errOut)
		}
	}
}

func TestHelp(t *testing.T) {
	for _, flag := range []string{"--help", "-h", "help"} {
		code, out, _ := runCLI(flag)
		if code != 0 || !strings.Contains(out, "usage: api-policy classify") {
			t.Fatalf("%s: exit %d, stdout %q", flag, code, out)
		}
	}
}

func TestFlagForms(t *testing.T) {
	file := fixture("r06_policy_positive.md")
	code, out, _ := runCLI("classify", "--format=md", "--policy="+fixture("policy.yml"), file)
	if code != 1 || !strings.HasPrefix(out, "# API change policy report") {
		t.Fatalf("exit %d, stdout %q", code, out)
	}
	code, out, _ = runCLI("classify", file, "--policy", fixture("policy.yml"), "--format", "json")
	if code != 1 || !strings.Contains(out, "SK090-R06") {
		t.Fatalf("exit %d, stdout %q", code, out)
	}
}

func TestPolicyFileChangesR06(t *testing.T) {
	file := fixture("r06_policy_positive.md")
	code, _, _ := runCLI("classify", file)
	if code != 0 {
		t.Fatalf("default policy: exit %d", code)
	}
	code, out, _ := runCLI("classify", file, "--policy", fixture("policy.yml"))
	if code != 1 || !strings.Contains(out, "SK090-R06") || !strings.Contains(out, "\"min_deprecation_days\": 90") {
		t.Fatalf("strict policy: exit %d, stdout %q", code, out)
	}
}

func TestReadAndPolicyErrors(t *testing.T) {
	code, _, errOut := runCLI("classify", fixture("does-not-exist.json"))
	if code != 2 || !strings.Contains(errOut, "io_error") {
		t.Fatalf("missing file: exit %d, stderr %q", code, errOut)
	}
	code, _, errOut = runCLI("classify", fixture("empty.json"), "--policy", fixture("does-not-exist.yml"))
	if code != 2 || !strings.Contains(errOut, "io_error") {
		t.Fatalf("missing policy: exit %d, stderr %q", code, errOut)
	}
	code, _, errOut = runCLI("classify", fixture("empty.json"), "--policy", fixture("bad_policy.yml"))
	if code != 2 || !strings.Contains(errOut, "invalid_policy") {
		t.Fatalf("bad policy: exit %d, stderr %q", code, errOut)
	}
	var out, errBuf bytes.Buffer
	big := fakeReader(map[string]string{"big.json": strings.Repeat(" ", apibreakingchangepolicy.MaxInputBytes+1)})
	if code := apibreakingchangepolicy.Run([]string{"classify", "big.json"}, &out, &errBuf, big); code != 2 || !strings.Contains(errBuf.String(), "input_too_large") {
		t.Fatalf("oversized file: exit %d, stderr %q", code, errBuf.String())
	}
}

func TestEmptyFileExitsZero(t *testing.T) {
	var out, errOut bytes.Buffer
	empty := fakeReader(map[string]string{"empty.md": ""})
	if code := apibreakingchangepolicy.Run([]string{"classify", "empty.md", "--format", "md"}, &out, &errOut, empty); code != 0 {
		t.Fatalf("exit = %d, stderr %q", code, errOut.String())
	}
}

func ExampleClassify() {
	changes, _ := apibreakingchangepolicy.ParseChanges([]byte("- remove_field | GET /users#email | new_version=true"))
	report := apibreakingchangepolicy.Classify(changes, apibreakingchangepolicy.DefaultPolicy())
	fmt.Println(report.Summary.Breaking, report.ExitCode())
	// Output: 1 1
}
