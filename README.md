# absensi

Small Go CLI that reports rows present in one CSV but absent from another.

```
absensi <header_name> <csv1> <csv2>
```

Rows are compared by the exact value of the `header_name` column: the program prints csv1's header followed by every csv1 row whose key does not appear in csv2. csv1 order and duplicate rows are preserved. An empty or header-only csv2 means every csv1 row is printed.

## Example

`a.csv`:

```csv
id,name,dept
1,Alice,Eng
2,Bob,Sales
3,"Carol, Jr.",Eng
```

`b.csv`:

```csv
id,name
2,Bob
4,Dave
```

```
$ absensi id a.csv b.csv
id,name,dept
1,Alice,Eng
3,"Carol, Jr.",Eng
```

CSV parsing and serialization use the Go standard library (`encoding/csv`). Quoted fields with commas, escaped quotes, and embedded newlines are handled; rows with fewer columns than the header are allowed and compare as empty values.

## Build and test

The Go toolchain is provided by [devbox](https://www.jetify.com/devbox); no system Go install is required. Enter the dev shell first, then run the usual Go commands:

```sh
devbox install     # fetch the pinned toolchain once
devbox shell

go build -o absensi .
go test ./...
go vet ./...
gofmt -l .         # lists files that need formatting
```

Leave the shell with `exit`.

## Install

From inside `devbox shell`, build and copy the binary somewhere on `PATH`:

```sh
go build -o absensi .
install -Dm755 absensi ~/.local/bin/absensi
```

Or let the Go toolchain do it:

```sh
GOBIN="$HOME/.local/bin" go install .
```

Remove it with `rm ~/.local/bin/absensi`.

## Exit codes

| Code | Meaning |
| ---- | ------- |
| 0 | Success |
| 1 | I/O error (for example a missing input file, or a failed write) |
| 2 | Usage error, malformed CSV, or missing column |

## Layout

- `internal/csvdiff/csvdiff.go` — row selection logic
- `main.go` — CLI, CSV I/O, and exit code mapping
- `internal/csvdiff/csvdiff_test.go`, `main_test.go` — unit and end-to-end tests
