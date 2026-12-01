# absensi

Small OCaml CLI that reports rows present in one CSV but absent from another.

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

Quoted fields with commas, escaped quotes, and embedded newlines are handled by [ocaml-csv](https://github.com/Chris00/ocaml-csv).

## Build and test

The toolchain is provided by [devenv](https://devenv.sh); `opam` is not used.

```sh
devenv shell

dune build
dune runtest
dune exec absensi -- id a.csv b.csv
dune build @fmt          # dune build @fmt --auto-promote to rewrite
```

The built binary is also available at `_build/install/default/bin/absensi`.

## Install

Install per-user into `~/.local` (no root or opam required):

```sh
devenv shell

dune build
dune install --prefix "$HOME/.local"
```

This creates `~/.local/bin/absensi`. Make sure that directory is on your `PATH`, then run `absensi` from anywhere. Re-run the install after rebuilding, or remove it with:

```sh
dune uninstall --prefix "$HOME/.local"
```

To copy only the executable instead of installing the library metadata:

```sh
devenv shell -- dune build
install -Dm755 _build/install/default/bin/absensi ~/.local/bin/absensi
```

The binary is linked against this devenv/Nix environment, so build it on each machine rather than copying it to a machine without those Nix store paths.

## Exit codes

| Code | Meaning |
| ---- | ------- |
| 0 | Success |
| 1 | I/O error (for example a missing input file) |
| 2 | Usage error, malformed CSV, or missing column |

## Layout

- `lib/csv_diff.ml` — row selection logic
- `bin/main.ml` — CLI entrypoint
- `test/test_csv.ml` — unit tests
