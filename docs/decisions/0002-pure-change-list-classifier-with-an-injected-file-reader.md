# Pure change-list classifier with an injected file reader

Status: accepted (generated, pending human review)

## Context

The api-policy tool must classify contract changes deterministically, with no network, no environment reads and exit codes 0/1/2, and must be testable without a real file system or binary. The ficha excludes computing diffs between contracts and no dependencies are allowed.

## Decision

Implement the tool as one Go package with pure functions (ParseChanges, ParsePolicy, Classify, Report rendering) and a Run function that takes its writers and a readFile function. Changes come as JSON or Markdown bullets in a documented format; the policy file is a flat YAML subset parsed by hand. Every failure is a typed Error with a stable code, and every input has a size limit.

## Consequences

Tests run entirely in memory or on small testdata fixtures and output is byte-identical across runs. OpenAPI snippets are not parsed, so callers (or an upstream diff tool) must supply the change list, and the policy file cannot use full YAML features. Verdicts depend on the declared change kind, so they are heuristics.
