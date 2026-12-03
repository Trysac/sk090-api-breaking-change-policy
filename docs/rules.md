# Rules

Every rule id is stable. Rules work on the declared change list, so they are heuristics: a wrong `kind` gives a wrong verdict.

## SK090-R01

- What: a field, endpoint or enum value is removed (`remove_field`, `remove_endpoint`, `remove_enum_value`). Verdict: breaking, severity error.
- Why: clients that read, call or send the removed surface fail.
- Fix: keep it during a deprecation period, or ship the removal in a new API version.
- Caveat: removing a value no client ever used is harmless, but the tool cannot know that.

## SK090-R02

- What: an optional input becomes required (`optional_to_required`). Verdict: breaking, severity error.
- Why: existing requests that omit it are rejected.
- Fix: keep it optional with a default, or require it only in a new version.
- Caveat: if the server already applied a default, the change is safer than it looks.

## SK090-R03

- What: the type or format of a value changes (`type_change`, `format_change`) and `from` differs from `to`. Verdict: breaking, severity error.
- Why: clients parse or send the old shape, for example `integer` becoming `string`.
- Fix: add a new field with the new type and deprecate the old one.
- Caveat: widening such as int32 to int64 may be safe for some clients; the tool treats every difference as breaking.

## SK090-R04

- What: validation of an input is tightened (`tighten_validation`). Verdict: risky, severity warning.
- Why: inputs accepted before may be rejected now.
- Fix: announce the change, monitor rejected requests, and roll it out gradually.
- Caveat: whether any client sends the newly invalid input is unknown; the tool only flags the risk.

## SK090-R05

- What: a breaking change (R01, R02 or R03) has neither `new_version=true` nor `deprecation_plan=true`. Severity error.
- Why: clients have no migration path.
- Fix: publish a new version or add a deprecation plan.
- Caveat: the flags are declarations by the author; the tool does not verify that a version or plan exists.

## SK090-R06

- What: a `deprecate` change has no `retirement_date` and no `sunset_header=true`; with `require_sunset_header: true` in the policy it also fires when the Sunset header is missing. Severity warning.
- Why: clients cannot plan when the feature disappears.
- Fix: publish a retirement date and send the `Sunset` header (and `Deprecation` header) on affected responses.
- Caveat: the tool cannot see the real response headers, only what the change list declares.
