# api-breaking-change-policy

Classify API contract changes as breaking, risky or safe and define a deprecation and versioning policy.
`api-policy` is a deterministic Go CLI: no network, no environment reads, and it never executes the analysed code.
It reads a list of already detected changes; computing the diff between contracts is out of scope.

## Install

```sh
go install github.com/Trysac/sk090-api-breaking-change-policy/cmd/api-policy@latest
```

The free Lite skill in `skill/api-breaking-change-policy/` needs no build: it ships POSIX sh and awk scripts.

## Use it in an agent

To use it in an agent, copy the folder `skill/api-breaking-change-policy/` to where it looks for skills (Claude Code: `~/.claude/skills/`), start a new session and ask for the task ("Does this change break the API?") or call `/api-breaking-change-policy`.

## Usage

```sh
api-policy classify <changes-file> [--policy policy.yml] [--format json|md]
```

The changes file is JSON or Markdown bullets (`kind | target | key=value ...`), see `docs/usage.md`.

```sh
echo '- remove_field | GET /users/{id}#email' > changes.md
api-policy classify changes.md --format md
```

```text
# API change policy report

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
```

Rules are listed in `docs/rules.md`.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | no findings (an empty changes file also exits 0) |
| 1 | at least one finding |
| 2 | usage error, unreadable file or malformed input |
