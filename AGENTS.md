# AGENTS.md

OCaml is gone; this is a Go CLI. `absensi <header_name> <csv1> <csv2>` prints csv1's header plus every row whose value in the named column does not appear in csv2. CSV I/O uses the standard library; there are no third-party modules and no `go.sum`.

## Layout

- `internal/csvdiff/csvdiff.go` — `SelectMissing(headerName string, base, other [][]string) ([][]string, error)`: compares rows by the named column, keeps csv1 order and duplicates. Errors are `ErrEmptyCSV1` / `*MissingColumnError`, rendered by `Error()`.
- `main.go` — CLI, CSV load/write, and exit code mapping; `run(args, stdout, stderr) int` is the testable entrypoint behind `main`.
- `internal/csvdiff/csvdiff_test.go`, `main_test.go` — unit tests for selection, parsing/rendering, and end-to-end exit codes.

## Commands

The toolchain comes from devbox (`devbox.json` pins `go@1.27`); there is no system Go install to rely on. A stale shell will not see `go`, so either enter `devbox shell` or prefix commands. `devbox.json` deliberately defines no scripts — invoke the tools directly:

- `devbox run -- go build -o absensi .` — builds `./absensi`
- `devbox run -- go test ./...`
- `devbox run -- go vet ./...`
- `devbox run -- gofmt -l .`
- `devbox run -- go test ./internal/csvdiff -run TestSelectMissing -v` — single package/tests
- `devbox run -- go run . id a.csv b.csv`

## Conventions and gotchas

- Errors are returned, not panicked: `main.go` never calls `panic` and no code calls `log.Fatal`; failures flow through `*failure` (`code` + `err`) and `report`.
- Exit codes: 0 success, 1 I/O (open/read/write), 2 usage, malformed CSV, or missing column. `report` defaults to 1 for errors that carry no code; keep the mapping in `run` explicit.
- CSV parsing/serialization must stay on `encoding/csv`. Do not hand-roll a parser, and do not enable `TrimLeadingSpace`: whitespace changes which keys match.
- `FieldsPerRecord = -1` is deliberate: ragged rows are accepted and a short row compares as `""` for the missing column, matching the original tool.
- Matching is exact string equality on the first occurrence of `header_name`; csv1's header is echoed, csv1 row order and duplicate rows are preserved. An empty csv2 is not an error; an empty csv1 is.
- csv2 is required to contain the column whenever it has a header row; a missing column is an error even when csv2 has no data rows.
- The CLI writes through `bufio` + `csv.Writer`; check `Writer.Error()` before flushing, and return write failures (including `EPIPE`) as exit code 1.
- `.devbox/` is generated and gitignored; never edit it. `devbox.lock` is tracked and regenerated when `devbox.json` changes. Do not add packages by hand-editing the lock.
