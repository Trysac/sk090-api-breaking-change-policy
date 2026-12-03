package apibreakingchangepolicy

import (
	"encoding/json"
	"io"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// ParseChanges reads a changes file. Text starting with '{' or '[' is JSON (an
// array of changes or an object with a "changes" array); anything else is
// Markdown where every bullet outside a code fence is one change written as
// "kind | target | key=value ...". Blank input yields no changes.
func ParseChanges(data []byte) ([]Change, error) {
	if len(data) > MaxInputBytes {
		return nil, newError(CodeInputTooLarge, "changes file exceeds %d bytes", MaxInputBytes)
	}
	if !utf8.Valid(data) {
		return nil, newError(CodeMalformed, "changes file is not valid UTF-8")
	}
	text := strings.TrimPrefix(string(data), "\ufeff")
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return []Change{}, nil
	}
	if trimmed[0] == '{' || trimmed[0] == '[' {
		return parseJSON(trimmed)
	}
	return parseMarkdown(text)
}

func parseJSON(text string) ([]Change, error) {
	dec := json.NewDecoder(strings.NewReader(text))
	dec.DisallowUnknownFields()
	var changes []Change
	if text[0] == '[' {
		if err := dec.Decode(&changes); err != nil {
			return nil, newError(CodeMalformed, "invalid JSON changes: %s", clip(err.Error()))
		}
	} else {
		var doc struct {
			Changes []Change `json:"changes"`
		}
		if err := dec.Decode(&doc); err != nil {
			return nil, newError(CodeMalformed, "invalid JSON changes: %s", clip(err.Error()))
		}
		changes = doc.Changes
	}
	var extra json.RawMessage
	if err := dec.Decode(&extra); err != io.EOF {
		return nil, newError(CodeMalformed, "unexpected data after the JSON document")
	}
	if len(changes) > MaxChanges {
		return nil, newError(CodeMalformed, "more than %d changes", MaxChanges)
	}
	if changes == nil {
		changes = []Change{}
	}
	for i := range changes {
		index := i + 1
		where := "change " + strconv.Itoa(index)
		if err := finish(&changes[i], index, where); err != nil {
			return nil, err
		}
	}
	return changes, nil
}

func parseMarkdown(text string) ([]Change, error) {
	changes := []Change{}
	headings := 0
	inFence := false
	for i, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "```") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		if strings.HasPrefix(line, "#") {
			headings++
			continue
		}
		if !strings.HasPrefix(line, "- ") && !strings.HasPrefix(line, "* ") {
			continue
		}
		if len(changes) >= MaxChanges {
			return nil, newError(CodeMalformed, "more than %d changes", MaxChanges)
		}
		lineNo := i + 1
		index := len(changes) + 1
		change, err := parseBullet(line[2:], lineNo, index)
		if err != nil {
			return nil, err
		}
		changes = append(changes, change)
	}
	if inFence {
		return nil, newError(CodeMalformed, "unclosed code fence")
	}
	if len(changes) == 0 && headings == 0 {
		return nil, newError(CodeMalformed, "no changes found: expected JSON or Markdown bullets")
	}
	return changes, nil
}

func parseBullet(body string, lineNo, index int) (Change, error) {
	where := "line " + strconv.Itoa(lineNo)
	parts := strings.Split(body, "|")
	if len(parts) < 2 || len(parts) > 3 {
		return Change{}, newError(CodeMalformed, "%s: expected 'kind | target [| key=value ...]'", where)
	}
	change := Change{Kind: strings.TrimSpace(parts[0]), Target: strings.TrimSpace(parts[1])}
	if len(parts) == 3 {
		for _, pair := range strings.Fields(parts[2]) {
			if err := setAttr(&change, pair, where); err != nil {
				return Change{}, err
			}
		}
	}
	if err := finish(&change, index, where); err != nil {
		return Change{}, err
	}
	return change, nil
}

func setAttr(c *Change, pair, where string) error {
	key, value, ok := strings.Cut(pair, "=")
	if !ok || value == "" {
		return newError(CodeMalformed, "%s: attribute %q is not key=value", where, clip(pair))
	}
	texts := map[string]*string{"id": &c.ID, "from": &c.From, "to": &c.To, "retirement_date": &c.RetirementDate}
	flags := map[string]*bool{"new_version": &c.NewVersion, "deprecation_plan": &c.DeprecationPlan, "sunset_header": &c.SunsetHeader}
	if target, found := texts[key]; found {
		*target = value
		return nil
	}
	if target, found := flags[key]; found {
		flag, valid := parseFlag(value)
		if !valid {
			return newError(CodeMalformed, "%s: %s must be true or false", where, key)
		}
		*target = flag
		return nil
	}
	return newError(CodeMalformed, "%s: unknown attribute %q", where, clip(key))
}

func parseFlag(value string) (bool, bool) {
	switch value {
	case "true":
		return true, true
	case "false":
		return false, true
	}
	return false, false
}

// finish validates a change and fills in its default id.
func finish(c *Change, index int, where string) error {
	c.Kind = strings.TrimSpace(c.Kind)
	c.Target = strings.TrimSpace(c.Target)
	fields := []string{c.ID, c.Kind, c.Target, c.From, c.To, c.RetirementDate}
	for _, field := range fields {
		if len(field) > MaxFieldLen {
			return newError(CodeMalformed, "%s: a field exceeds %d characters", where, MaxFieldLen)
		}
	}
	if !knownKind(c.Kind) {
		return newError(CodeMalformed, "%s: unknown kind %q", where, clip(c.Kind))
	}
	if c.Target == "" {
		return newError(CodeMalformed, "%s: target is required", where)
	}
	if (c.Kind == KindTypeChange || c.Kind == KindFormatChange) && (c.From == "" || c.To == "") {
		return newError(CodeMalformed, "%s: %s needs from and to", where, c.Kind)
	}
	if c.RetirementDate != "" {
		if _, err := time.Parse("2006-01-02", c.RetirementDate); err != nil {
			return newError(CodeMalformed, "%s: retirement_date %q is not YYYY-MM-DD", where, clip(c.RetirementDate))
		}
	}
	if c.ID == "" {
		c.ID = "change-" + strconv.Itoa(index)
	}
	return nil
}

// ParsePolicy reads a policy file: flat "key: value" lines (a small YAML
// subset) with the keys min_deprecation_days, versioning and
// require_sunset_header. Missing keys keep their defaults.
func ParsePolicy(data []byte) (Policy, error) {
	policy := DefaultPolicy()
	if len(data) > MaxPolicyBytes {
		return policy, newError(CodeInvalidPolicy, "policy file exceeds %d bytes", MaxPolicyBytes)
	}
	if !utf8.Valid(data) {
		return policy, newError(CodeInvalidPolicy, "policy file is not valid UTF-8")
	}
	seen := map[string]bool{}
	for i, raw := range strings.Split(string(data), "\n") {
		lineNo := i + 1
		line := strings.TrimSpace(stripComment(raw))
		if line == "" || line == "---" {
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			return policy, newError(CodeInvalidPolicy, "policy line %d: expected key: value", lineNo)
		}
		key = strings.TrimSpace(key)
		value = unquote(strings.TrimSpace(value))
		if seen[key] {
			return policy, newError(CodeInvalidPolicy, "policy line %d: duplicate key %q", lineNo, clip(key))
		}
		seen[key] = true
		if err := applyPolicyKey(&policy, key, value, lineNo); err != nil {
			return policy, err
		}
	}
	return policy, nil
}

func applyPolicyKey(policy *Policy, key, value string, lineNo int) error {
	switch key {
	case "min_deprecation_days":
		days, err := strconv.Atoi(value)
		if err != nil || days < 1 || days > 3650 {
			return newError(CodeInvalidPolicy, "policy line %d: min_deprecation_days must be an integer from 1 to 3650", lineNo)
		}
		policy.MinDeprecationDays = days
	case "versioning":
		switch value {
		case "url", "header", "date", "semver":
			policy.Versioning = value
		default:
			return newError(CodeInvalidPolicy, "policy line %d: versioning must be url, header, date or semver", lineNo)
		}
	case "require_sunset_header":
		flag, ok := parseFlag(value)
		if !ok {
			return newError(CodeInvalidPolicy, "policy line %d: require_sunset_header must be true or false", lineNo)
		}
		policy.RequireSunsetHeader = flag
	default:
		return newError(CodeInvalidPolicy, "policy line %d: unknown key %q", lineNo, clip(key))
	}
	return nil
}

func stripComment(line string) string {
	if strings.HasPrefix(strings.TrimSpace(line), "#") {
		return ""
	}
	if i := strings.Index(line, " #"); i >= 0 {
		return line[:i]
	}
	return line
}

func unquote(value string) string {
	if len(value) >= 2 {
		first := value[0]
		last := value[len(value)-1]
		if first == last && (first == '"' || first == '\'') {
			return value[1 : len(value)-1]
		}
	}
	return value
}
