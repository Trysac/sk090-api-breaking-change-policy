package apibreakingchangepolicy

import "fmt"

// MaxInputBytes is the largest changes file accepted, in bytes.
const MaxInputBytes = 1 << 20

// MaxPolicyBytes is the largest policy file accepted, in bytes.
const MaxPolicyBytes = 64 << 10

// MaxChanges is the largest number of changes accepted in one file.
const MaxChanges = 10000

// MaxFieldLen is the longest accepted value of a single change field.
const MaxFieldLen = 200

// CodeUsage is the code of command-line usage errors.
const CodeUsage = "usage"

// CodeInputTooLarge is the code of errors raised when an input exceeds its size limit.
const CodeInputTooLarge = "input_too_large"

// CodeMalformed is the code of errors raised for a malformed changes file.
const CodeMalformed = "malformed_input"

// CodeInvalidPolicy is the code of errors raised for an invalid policy file.
const CodeInvalidPolicy = "invalid_policy"

// CodeIO is the code of errors raised when a file cannot be read.
const CodeIO = "io_error"

// Error is the single error type returned by the library.
type Error struct {
	// Code is a stable machine-readable identifier such as "malformed_input".
	Code string

	// Message describes the problem and never carries more than a short excerpt of the input.
	Message string
}

// Error implements the error interface.
func (e *Error) Error() string {
	return "apibreakingchangepolicy: " + e.Code + ": " + e.Message
}

func newError(code, format string, args ...any) *Error {
	return &Error{Code: code, Message: fmt.Sprintf(format, args...)}
}

// clip shortens untrusted text so that error messages stay small.
func clip(text string) string {
	runes := []rune(text)
	if len(runes) > 32 {
		return string(runes[:32]) + "..."
	}
	return text
}

// Severity ranks a finding.
type Severity string

// SeverityError marks findings about incompatible or unplanned changes.
const SeverityError Severity = "error"

// SeverityWarning marks findings about risky or incomplete changes.
const SeverityWarning Severity = "warning"

// Verdict is the compatibility classification of one change.
type Verdict string

// VerdictBreaking marks a change that breaks existing clients.
const VerdictBreaking Verdict = "breaking"

// VerdictRisky marks a change that may break some clients.
const VerdictRisky Verdict = "risky"

// VerdictSafe marks a change that keeps every existing client working.
const VerdictSafe Verdict = "safe"

// KindRemoveField is a removed response or request field.
const KindRemoveField = "remove_field"

// KindRemoveEndpoint is a removed endpoint.
const KindRemoveEndpoint = "remove_endpoint"

// KindRemoveEnumValue is a removed enum value.
const KindRemoveEnumValue = "remove_enum_value"

// KindOptionalToRequired is an optional input that becomes required.
const KindOptionalToRequired = "optional_to_required"

// KindTypeChange is a changed type; it needs from and to.
const KindTypeChange = "type_change"

// KindFormatChange is a changed format; it needs from and to.
const KindFormatChange = "format_change"

// KindTightenValidation is a stricter validation of an input.
const KindTightenValidation = "tighten_validation"

// KindAddOptionalField is a new optional field.
const KindAddOptionalField = "add_optional_field"

// KindAddEndpoint is a new endpoint.
const KindAddEndpoint = "add_endpoint"

// KindAddEnumValue is a new enum value.
const KindAddEnumValue = "add_enum_value"

// KindRequiredToOptional is a required input that becomes optional.
const KindRequiredToOptional = "required_to_optional"

// KindLoosenValidation is a more permissive validation of an input.
const KindLoosenValidation = "loosen_validation"

// KindDeprecate is the announcement of a future removal.
const KindDeprecate = "deprecate"

// RuleRemoval is SK090-R01: removed field, endpoint or enum value.
const RuleRemoval = "SK090-R01"

// RuleOptionalToRequired is SK090-R02: optional input becomes required.
const RuleOptionalToRequired = "SK090-R02"

// RuleTypeChange is SK090-R03: changed type or format.
const RuleTypeChange = "SK090-R03"

// RuleTightenedValidation is SK090-R04: stricter validation.
const RuleTightenedValidation = "SK090-R04"

// RuleNoMigrationPath is SK090-R05: breaking change without new version or deprecation plan.
const RuleNoMigrationPath = "SK090-R05"

// RuleDeprecationWithoutSunset is SK090-R06: deprecation without retirement date or Sunset header.
const RuleDeprecationWithoutSunset = "SK090-R06"

const strategyDeprecation = "deprecation-period"

const strategyNewVersion = "new-version"

const strategyUndecided = "undecided: publish a new version or plan a deprecation"

const strategyMonitor = "announce-and-monitor"

const strategyAdditive = "additive"

// Rule describes one policy rule.
type Rule struct {
	ID       string
	Severity Severity
	Title    string
}

// Rules returns every rule the tool implements, ordered by id.
func Rules() []Rule {
	return []Rule{
		{RuleRemoval, SeverityError, "Removed field, endpoint or enum value"},
		{RuleOptionalToRequired, SeverityError, "Optional input becomes required"},
		{RuleTypeChange, SeverityError, "Changed type or format"},
		{RuleTightenedValidation, SeverityWarning, "Tightened validation"},
		{RuleNoMigrationPath, SeverityError, "Breaking change without new version or deprecation plan"},
		{RuleDeprecationWithoutSunset, SeverityWarning, "Deprecation without retirement date or Sunset header"},
	}
}

func severityOf(id string) Severity {
	for _, rule := range Rules() {
		if rule.ID == id {
			return rule.Severity
		}
	}
	return SeverityError
}

// Kinds returns every accepted change kind.
func Kinds() []string {
	return []string{
		KindRemoveField,
		KindRemoveEndpoint,
		KindRemoveEnumValue,
		KindOptionalToRequired,
		KindTypeChange,
		KindFormatChange,
		KindTightenValidation,
		KindAddOptionalField,
		KindAddEndpoint,
		KindAddEnumValue,
		KindRequiredToOptional,
		KindLoosenValidation,
		KindDeprecate,
	}
}

func knownKind(kind string) bool {
	for _, known := range Kinds() {
		if known == kind {
			return true
		}
	}
	return false
}

// Change is one already detected contract change.
type Change struct {
	ID              string `json:"id,omitempty"`
	Kind            string `json:"kind"`
	Target          string `json:"target"`
	From            string `json:"from,omitempty"`
	To              string `json:"to,omitempty"`
	NewVersion      bool   `json:"new_version,omitempty"`
	DeprecationPlan bool   `json:"deprecation_plan,omitempty"`
	RetirementDate  string `json:"retirement_date,omitempty"`
	SunsetHeader    bool   `json:"sunset_header,omitempty"`
}

// Policy holds the deprecation and versioning settings.
type Policy struct {
	MinDeprecationDays  int    `json:"min_deprecation_days"`
	Versioning          string `json:"versioning"`
	RequireSunsetHeader bool   `json:"require_sunset_header"`
}

// DefaultPolicy returns the policy used when no policy file is given.
func DefaultPolicy() Policy {
	return Policy{MinDeprecationDays: 180, Versioning: "url", RequireSunsetHeader: false}
}

// Finding is one rule hit on one change.
type Finding struct {
	Rule     string   `json:"rule"`
	Severity Severity `json:"severity"`
	Change   int      `json:"change"`
	ID       string   `json:"id"`
	Target   string   `json:"target"`
	Message  string   `json:"message"`
}

// ChangeVerdict is the classification of one change.
type ChangeVerdict struct {
	Change   int      `json:"change"`
	ID       string   `json:"id"`
	Kind     string   `json:"kind"`
	Target   string   `json:"target"`
	Verdict  Verdict  `json:"verdict"`
	Strategy string   `json:"strategy"`
	Rules    []string `json:"rules"`
}

// Summary counts verdicts and findings.
type Summary struct {
	Changes  int `json:"changes"`
	Breaking int `json:"breaking"`
	Risky    int `json:"risky"`
	Safe     int `json:"safe"`
	Findings int `json:"findings"`
}

// Report is the full result of classifying a list of changes.
type Report struct {
	Tool     string          `json:"tool"`
	Summary  Summary         `json:"summary"`
	Policy   Policy          `json:"policy"`
	Verdicts []ChangeVerdict `json:"verdicts"`
	Findings []Finding       `json:"findings"`
	Notices  []string        `json:"notices"`
}

// ExitCode returns 0 when the report has no findings and 1 otherwise.
func (r Report) ExitCode() int {
	if len(r.Findings) > 0 {
		return 1
	}
	return 0
}

// primaryRule returns the classification rule of a change, or an empty string for a safe change.
func primaryRule(c Change) string {
	switch c.Kind {
	case KindRemoveField, KindRemoveEndpoint, KindRemoveEnumValue:
		return RuleRemoval
	case KindOptionalToRequired:
		return RuleOptionalToRequired
	case KindTypeChange, KindFormatChange:
		if c.From != c.To {
			return RuleTypeChange
		}
	case KindTightenValidation:
		return RuleTightenedValidation
	}
	return ""
}

func verdictFor(rule string) Verdict {
	switch rule {
	case RuleRemoval, RuleOptionalToRequired, RuleTypeChange:
		return VerdictBreaking
	case RuleTightenedValidation:
		return VerdictRisky
	}
	return VerdictSafe
}

func needsSunset(c Change, p Policy) bool {
	if c.SunsetHeader {
		return false
	}
	return c.RetirementDate == "" || p.RequireSunsetHeader
}

func describe(rule string, c Change) string {
	switch rule {
	case RuleRemoval:
		return c.Kind + " removes " + c.Target + ", which clients may rely on"
	case RuleOptionalToRequired:
		return "optional input becomes required; requests that omit it are rejected"
	case RuleTypeChange:
		return fmt.Sprintf("type or format changes from %q to %q; clients parse or send the old shape", c.From, c.To)
	case RuleTightenedValidation:
		return "validation is tightened; inputs accepted before may be rejected"
	case RuleNoMigrationPath:
		return "breaking change has neither a new API version nor a deprecation plan"
	case RuleDeprecationWithoutSunset:
		if c.RetirementDate == "" && !c.SunsetHeader {
			return "deprecation has neither a retirement date nor a Sunset header"
		}
		return "policy requires a Sunset header and the deprecation does not declare one"
	}
	return ""
}

func strategyOf(c Change, verdict Verdict) string {
	switch {
	case c.Kind == KindDeprecate:
		return strategyDeprecation
	case verdict == VerdictBreaking && c.NewVersion:
		return strategyNewVersion
	case verdict == VerdictBreaking && c.DeprecationPlan:
		return strategyDeprecation
	case verdict == VerdictBreaking:
		return strategyUndecided
	case verdict == VerdictRisky:
		return strategyMonitor
	}
	return strategyAdditive
}

func noticesFor(index int, id, strategy string, c Change, p Policy) []string {
	switch strategy {
	case strategyDeprecation:
		text := fmt.Sprintf("Change %d (%s): announce now and retire no earlier than %d days after the announcement.", index, id, p.MinDeprecationDays)
		if c.RetirementDate != "" {
			text += " Retirement date: " + c.RetirementDate + "."
		}
		if c.SunsetHeader {
			text += " Send the Sunset header."
		}
		return []string{text}
	case strategyNewVersion:
		return []string{fmt.Sprintf("Change %d (%s): publish the new %s-versioned API and keep the old version until the deprecation period ends.", index, id, p.Versioning)}
	}
	return nil
}

// Classify applies the SK090 rules to the changes and returns the verdicts,
// findings and deprecation notices. The result order follows the input order.
func Classify(changes []Change, policy Policy) Report {
	report := Report{Tool: "api-policy", Policy: policy, Verdicts: []ChangeVerdict{}, Findings: []Finding{}, Notices: []string{}}
	for i, change := range changes {
		index := i + 1
		id := change.ID
		if id == "" {
			id = fmt.Sprintf("change-%d", index)
		}
		primary := primaryRule(change)
		verdict := verdictFor(primary)
		rules := []string{}
		add := func(rule string) {
			rules = append(rules, rule)
			report.Findings = append(report.Findings, Finding{Rule: rule, Severity: severityOf(rule), Change: index, ID: id, Target: change.Target, Message: describe(rule, change)})
		}
		if primary != "" {
			add(primary)
		}
		if verdict == VerdictBreaking && !change.NewVersion && !change.DeprecationPlan {
			add(RuleNoMigrationPath)
		}
		if change.Kind == KindDeprecate && needsSunset(change, policy) {
			add(RuleDeprecationWithoutSunset)
		}
		strategy := strategyOf(change, verdict)
		report.Verdicts = append(report.Verdicts, ChangeVerdict{Change: index, ID: id, Kind: change.Kind, Target: change.Target, Verdict: verdict, Strategy: strategy, Rules: rules})
		report.Notices = append(report.Notices, noticesFor(index, id, strategy, change, policy)...)
		switch verdict {
		case VerdictBreaking:
			report.Summary.Breaking++
		case VerdictRisky:
			report.Summary.Risky++
		default:
			report.Summary.Safe++
		}
	}
	report.Summary.Changes = len(changes)
	report.Summary.Findings = len(report.Findings)
	return report
}
