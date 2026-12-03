# Usage

```sh
api-policy classify <changes-file> [--policy policy.yml] [--format json|md]
```

| Flag | Meaning |
|---|---|
| `--format json` | JSON report (default), indented, trailing newline |
| `--format md` | Markdown report |
| `--policy FILE` | policy file; both `--flag value` and `--flag=value` work, flags may come before or after the file |

The report goes to stdout, errors to stderr as `api-policy: <code>: <message>`.
The tool reads only the files named on the command line, uses no network and no environment variables, and output is byte-identical across runs on the same input.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | no findings; an empty changes file also exits 0 |
| 1 | at least one finding |
| 2 | usage error, unreadable file, malformed changes or policy file, input over the size limit |

## Changes file format

The format is detected from the first non-blank character: `{` or `[` means JSON, anything else is Markdown.

### JSON

An array of changes, or an object with a `changes` array. Unknown fields are rejected.

```json
{"changes": [
  {"id": "c1", "kind": "type_change", "target": "GET /orders/{id}#total", "from": "integer", "to": "string", "new_version": true}
]}
```

### Markdown

Every bullet (`- ` or `* `) outside a code fence is one change: `kind | target | key=value ...`. Headings, prose and fenced code are ignored. A non-blank file with neither bullets nor headings is malformed.

```text
- remove_field | GET /users/{id}#email | new_version=true
- deprecate | GET /v1/orders | retirement_date=2030-01-31 sunset_header=true
```

### Fields

| Field | Required | Meaning |
|---|---|---|
| `kind` | yes | one of the kinds below |
| `target` | yes | what changed, free text such as `GET /users/{id}#email` |
| `id` | no | label used in reports; defaults to `change-N` |
| `from`, `to` | for `type_change` and `format_change` | old and new type or format |
| `new_version` | no | `true` when a new API version carries the change |
| `deprecation_plan` | no | `true` when a deprecation period is planned |
| `retirement_date` | no | `YYYY-MM-DD` |
| `sunset_header` | no | `true` when the `Sunset` header is sent |

Kinds: `remove_field`, `remove_endpoint`, `remove_enum_value`, `optional_to_required`, `type_change`, `format_change`, `tighten_validation` (verdicts per `docs/rules.md`), and the safe kinds `add_optional_field`, `add_endpoint`, `add_enum_value`, `required_to_optional`, `loosen_validation` and `deprecate`.

Limits: 1 MiB per file, 10000 changes, 200 characters per field.

## Policy file

Flat `key: value` lines (a small YAML subset); `#` comments and quotes are allowed.

| Key | Default | Meaning |
|---|---|---|
| `min_deprecation_days` | 180 | minimum days between announcement and retirement (1 to 3650) |
| `versioning` | url | `url`, `header`, `date` or `semver` |
| `require_sunset_header` | false | when true, SK090-R06 also fires for deprecations without a `Sunset` header |

## Strategies in the report

| Strategy | Chosen when |
|---|---|
| `new-version` | breaking change with `new_version=true` |
| `deprecation-period` | `deprecate` change, or breaking change with `deprecation_plan=true` |
| `undecided: publish a new version or plan a deprecation` | breaking change with neither |
| `announce-and-monitor` | risky change |
| `additive` | safe change |
