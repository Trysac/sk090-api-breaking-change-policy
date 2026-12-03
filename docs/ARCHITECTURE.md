# Architecture

`apibreakingchangepolicy` is a single Go package plus a thin command, `cmd/api-policy`.

| File | Role |
|---|---|
| `apibreakingchangepolicy.go` | types, rule ids, `Classify` |
| `parse.go` | `ParseChanges` (JSON or Markdown) and `ParsePolicy` |
| `report.go` | JSON and Markdown rendering |
| `cli.go` | `Run`, the testable command line |

## Decisions

- All logic is pure: `Run` receives its writers and a `readFile` function, so no test touches the network, the clock or the environment.
- One typed `Error` with a stable `Code` is returned for every failure; messages quote at most 32 characters of untrusted input.
- Inputs have size limits (1 MiB, 10000 changes, 200 characters per field); the format has no recursion beyond the JSON decoder.
- Findings are emitted in input order and, per change, in rule order, so output is deterministic.
- The policy file is a flat YAML subset parsed by hand to keep the module dependency free.
- The Lite skill reimplements only R01 in POSIX sh and awk so it works without building the CLI.
