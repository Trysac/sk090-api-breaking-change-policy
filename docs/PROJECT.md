# Project record

## Objective

Classify API contract changes as breaking, risky or safe and define a deprecation and versioning policy. Reads a change list or OpenAPI snippets; outputs a policy and per-change verdicts

## Scope

- In scope: the public API documented in [README.md](../README.md), documented and tested.
- Out of scope: anything that needs dependencies or I/O without an accepted ADR.

## Timeline

| Date | Event |
|---|---|
| 2026 | Repository created from the factory utility template. |

## Effort metrics

Measured values only; a value that has not been measured stays "pending measurement".

| Metric | Value |
|---|---|
| Tokens (input / output) | 459688 / 112099 |
| Hours (human) | pending measurement |
| Cost (USD) | 0.8802 |

## Factory run sk090 (measured from API usage)

| Date (UTC) | Phase | Model | Batch | Input | Output | Cache write | Cache read | Cost (USD) |
|---|---|---|---|---|---|---|---|---|
| 2026-12-03 | generation | claude-sonnet-5-5 | yes | 4725 | 90607 | 0 | 5250 | 0.4580 |
| 2026-12-03 | fix-1 | claude-sonnet-5-5 | no | 6 | 700 | 18890 | 36002 | 0.0578 |
| 2026-12-03 | fix-2 | claude-sonnet-5-5 | no | 8 | 1972 | 9773 | 62685 | 0.0504 |
| 2026-12-03 | audit | claude-sonnet-5-5 | no | 12 | 5499 | 51076 | 156465 | 0.1984 |
| 2026-12-03 | fix-3 | claude-sonnet-5-5 | no | 16 | 4069 | 20309 | 185230 | 0.1100 |
| 2026-12-03 | docs | claude-haiku-5-5 | no | 9289 | 9252 | 0 | 0 | 0.0056 |

Total: $0.8802. Prices: Anthropic list prices. Providers serve the current version of each model id, so the date tells which version answered; versions, launch stages and price sources per line are in the factory's model register (docs/MODELS.md).
