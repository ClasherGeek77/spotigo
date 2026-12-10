# Code style

Readable code over fewer lines.

- One statement per line. No one-line conditionals: `if` bodies are always on their own lines, and an `if` has no
  init statement (`err := f()` on its own line, then `if err != nil`).
- No anonymous functions where a named function or method works. Use a small type with a method (see `spoofer` and
  `treeCopier`) instead of a closure. Tests use named stub types, not inline lambdas.
- Lines are at most 120 columns (`make line-length`).
- Errors are checked, wrapped with `%w` and a short context, and logged once where they are handled.
- Every package has a doc comment; exported names have doc comments that say why, not what.
- Constants for magic numbers (timeouts, intervals).
- Platform differences live in `internal/platform` or build-tagged files, never in `if runtime.GOOS` scattered around.

## Tests

- Table tests for pure functions; one behaviour per test, named for the behaviour.
- Fixtures, not shared state: `t.TempDir()`, `t.Setenv("HOME", ...)`, small `...Fixture` helpers. Tests never touch the
  real `~/.spotigo`.
- Network and browser code is split so the decision logic is a pure function that tests can call (`planWindows`,
  `parseControlURL`, `FindProfileOwner`, `FetchLatest` against `httptest`).

## Checks

`make check` runs gofmt, the line-length rule, `go vet` for macOS, Linux and Windows, `golangci-lint` (when installed)
and the tests. CI runs the same on all three operating systems.
