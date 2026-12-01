# AGENTS.md

OCaml CLI: `absensi <header_name> <csv1> <csv2>` prints csv1's header plus every row whose value in the named column does not appear in csv2. Built with Dune; CSV I/O comes from ocaml-csv.

## Layout

- `lib/csv_diff.ml` — `select_missing : ... -> (t, error) result`: compares rows by the named column, keeps csv1 order and duplicates. Errors are `Empty_csv1` / `Missing_column`, rendered by `error_message`.
- `bin/main.ml` — CLI and error plumbing; returns `(unit, failure) result`, exit 1 for I/O errors, 2 for usage/CSV/header errors.
- `test/test_csv.ml` — unit tests for parsing, rendering, and row selection.

## Commands

All tooling is devenv-provided; `opam` is not installed. A stale shell will not see `csv` or the OCaml toolchain, so prefix commands with `devenv shell --`:

- `devenv shell -- dune build`
- `devenv shell -- dune runtest`
- `devenv shell -- dune exec absensi -- <header_name> <csv1> <csv2>`
- Single test executable: `devenv shell -- dune exec ./test/test_csv.exe`
- Format check: `devenv shell -- dune build @fmt` (`--auto-promote` to rewrite; `.ocamlformat` pins 0.29.0).

## Conventions and gotchas

- Error handling uses `Result`, not exceptions. Do not add `raise`/`failwith` to `lib/` or `bin/`; the only `try ... with` allowed is the ocaml-csv boundary in `bin/main.ml` (`Sys_error`, `Csv.Failure`), which converts immediately to `failure`.
- CSV parsing/serialization must stay on ocaml-csv (`Csv` module), never a hand-rolled parser. It is supplied via `ocamlPackages.csv` in `devenv.nix`.
- Load with `~strip:false`; stripping whitespace changes which keys match.
- Matching is exact string equality on the first occurrence of `header_name`; csv1's header is echoed and duplicate csv1 rows are preserved.
- Add OCaml libraries by extending `packages` in `devenv.nix` from `config.languages.ocaml.packages` (the module's `languages.ocaml.packages` is a package set, not a list).
- `.devenv/` is generated and gitignored; never edit it. `devenv.lock` is tracked and regenerated when inputs change. `devenv.local.nix` / `devenv.local.yaml` are gitignored local overrides.
- The directory is not a git repository yet (`git init` has not been run).
