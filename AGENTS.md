# Engineering & AI Collaboration Guidelines

## Architecture and scope

`tstrading` is a Go library for economic calendar events and date ranges. See
the [package comment](event.go) and [README](README.md) for API usage.

| Path | Responsibility |
| --- | --- |
| [`event.go`](event.go) | Event and period types, formatting, comparison, and document IDs. |
| [`impact.go`](impact.go) | Impact levels and their display labels. |
| [`event_test.go`](event_test.go), [`testdata/`](testdata/) | External tests and golden fixtures for event display and document IDs. |

## Contract

- **Document IDs:** `Event.GenerateDocID` returns the lowercase SHA-256 hex
  digest of a versioned key. `tstrading:docid:v1:uid:` precedes `ExternalUID`
  and `Source` when `ExternalUID` is set. Otherwise,
  `tstrading:docid:v1:fallback:` precedes `Time`, `Country`, and `Name`, with
  `Time` formatted in UTC using `time.RFC3339` (no fractional seconds).
  Encode each field as its decimal byte length, a colon, and its raw bytes.
  The UID-based ID survives rescheduling if the source stays the same. Treat
  changes to either key format as persisted-ID migrations.
- **JSON and display:** Preserve `Event` JSON field names, `null` for nil
  pointers, and numeric impact values (`0` unknown, `1` low, `2` medium, `3`
  high). `Event.String` omits nil numeric rows, formats percentages with one
  decimal, and retains the timestamp's offset. The golden fixture captures
  the table layout and row order.
- **Comparison and periods:** `Event.NearEqual` ignores `ID` and `ExternalUID`,
  compares timestamps by instant, and uses half the smallest displayable unit
  as its numeric tolerance. `NewPeriodForDate` uses the calendar date in the
  input's location and returns inclusive UTC bounds for that date; it does not
  convert the input instant to UTC first.

## Quality and coding style

- **Errors:** Check every returned error and do not panic. Use the appropriate
  `tserr` constructor and wrap errors with context where appropriate.
- **Formatting:** Format Go code with `gofmt`.
- **File header:** Start every `.go` file with the thorsphere copyright notice
  and `SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0`. Follow the
  header in [`event.go`](event.go), including its reference to
  [`LICENSE.md`](LICENSE.md).
- **Imports:** Precede the import block with `// Import packages` and annotate
  every import inline, e.g. `"strings" // Import the strings package for string manipulation.`
- **Declaration comments:** Document all functions (exported or unexported),
  types, and package-level variables and constants. Start each doc comment
  with a complete sentence naming the symbol.
- **Atomic lines:** Comment every call, assignment, branch, and return,
  including defensive steps. Scaffolding such as braces needs no comment.
- **Structs:** Doc comment above every struct declaration, and a purpose
  comment appended to every field line, e.g.
  `ReadTimeout time.Duration // The maximum duration for reading the entire request body.`
- **Types:** State what each instance represents or provides. Explain the zero
  value when its meaning is not obvious.
- **Constants and variables:** For a group, use one doc comment plus an inline
  comment per member. A typed constant group may rely on the type's doc comment.
- **Function doc comments:** Begin with the function name and state the
  contract, not the implementation: what the function returns, or — for
  functions called for side effects — what it does. Refer to named
  parameters and results directly by name, without backquotes. Name
  results in the signature only when the comment must distinguish
  multiple results; otherwise omit them. Use idiomatic openers:
  "returns" for value-plus-error functions, "reports whether" for
  booleans. A comment that merely restates the function name or narrates
  implementation steps does not satisfy this rule — narration belongs on
  the atomic lines inside the body.

## Tests

- Add table-driven unit tests for every new feature or package function in
  the external test package `tstrading_test`. Use `tserr.NilFailed`,
  `tserr.NilExpected`, and `tserr.Empty` as appropriate for error assertions;
  use `tserr.EqualStr` for string mismatches and `t.Errorf` for composite values.
  Prefer testing through the public API. If direct access to unexported
  behavior is necessary, use `export_test.go` rather than expanding the public API.
- Use fixed timestamps for date and time tests. Follow the `tsfio.EvalGoldenFile`
  pattern in [`event_test.go`](event_test.go) for display and document IDs;
  update fixtures only for intentional output changes.
- Unit tests must not require installed editors or other external binaries,
  open real network sockets, or call remote services.

## Validation

Use a Go toolchain that meets the minimum in [`go.mod`](go.mod). For Go changes,
run the relevant checks:

- Build: `go build ./...`
- Test and check that `tstrading` package coverage exceeds 85%: `go test -cover ./...`
- Vet: `go vet ./...`
- Format: `gofmt -l .` (must produce no output)

Report which checks ran and note any failures or environment blockers.

## Changes, commits, and review

- Preserve exported signatures and observable behavior by default. In reviews,
  recommend a breaking change only when the benefit justifies the migration
  cost. Label it clearly, explain why, and give consumers migration steps.
- When changing a format or contract, update the affected code, tests,
  fixtures, Go documentation, and [README examples](README.md) together.
- Commits in this repository follow strict Conventional Commits:
  `<type>(<scope>)[!]: <imperative description>` with a header ≤72 characters,
  a mandatory parenthesized scope, a description of at least 3 characters,
  a body wrapped at 72 characters explaining what changed and why, and a
  `BREAKING CHANGE:` footer when consumers must adapt.
- AI-generated code requires human review, hardening, and an optimization pass
  before submission. This is an internal requirement.
- Follow [`CONTRIBUTING.md`](CONTRIBUTING.md) for external feedback. Use Issues
  for bug reports and feature ideas, and Discussions for questions. Direct
  code contributions via pull requests are not accepted.
  