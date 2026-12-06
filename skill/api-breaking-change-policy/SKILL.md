---
name: api-breaking-change-policy
description: "Classify API contract changes as breaking, risky or safe and define a deprecation and versioning policy. Reads a change list or OpenAPI snippets; outputs a policy and per-change verdicts. Use when an API contract changes or a deprecation and versioning policy is needed."
metadata:
  version: "1.0.0"
---

# API breaking change policy (Lite)

Classify contract changes that were already detected and draft a deprecation policy. Use it on your own APIs only.

## When to use

- "Does this change break the API?" or "define how to deprecate an endpoint".
- A diff of an OpenAPI file or routes with removed fields or changed types.
- A request for a versioning policy, or `Deprecation` and `Sunset` headers.

## When NOT to use

- Writing the API documentation: use api-docs-diataxis.
- Verifying consumers against a provider: use contract-testing-pact.
- Generating an OpenAPI diff from two specs: run a diff tool and feed its change list here.
- Agent tool schemas: use mcp-tool-design.
- Customer release notes for the change: use release-notes-for-stakeholders.

## Agent flow

1. Get the list of changes (from a diff tool or by hand) and write it as Markdown bullets: `- kind | target | key=value`.
2. Run `scripts/r01.sh <changes-file>` to find removals (SK090-R01).
3. Classify every other change with `references/classification-table.md`.
4. Choose a strategy per breaking change: additive, new version or deprecation period.
5. Write the deprecation calendar and the client notice.
6. Deliver the policy and one verdict per change.

## Scripts

`scripts/r01.sh` (POSIX sh, calls `scripts/r01.awk`) prints findings as `file:line: SK090-R01 message` and exits 0 without findings, 1 with findings, 2 on a usage error. It reads only the file you pass and uses no network.

## References

- `references/classification-table.md`: kind to verdict table.
- `references/deprecation-checklist.md`: checklist for a deprecation.
