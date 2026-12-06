package main

import (
	"bufio"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"

	"absensi/internal/csvdiff"
)

const usage = "usage: absensi <header_name> <csv1> <csv2>"

// failure is an error together with the exit code the CLI reports for it.
type failure struct {
	code int
	err  error
}

func (f *failure) Error() string { return f.err.Error() }
func (f *failure) Unwrap() error { return f.err }

func fail(code int, err error) *failure { return &failure{code: code, err: err} }

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) != 3 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	headerName, csv1Path, csv2Path := args[0], args[1], args[2]

	base, err := loadCSV(csv1Path)
	if err != nil {
		return report(stderr, err)
	}
	other, err := loadCSV(csv2Path)
	if err != nil {
		return report(stderr, err)
	}
	rows, err := csvdiff.SelectMissing(headerName, base, other)
	if err != nil {
		return report(stderr, fail(2, err))
	}
	if err := writeCSV(stdout, rows); err != nil {
		return report(stderr, fail(1, err))
	}
	return 0
}

// report prints err as an error line and returns its exit code, defaulting to 1
// (I/O failure) for errors that carry no code.
func report(stderr io.Writer, err error) int {
	code := 1
	var f *failure
	if errors.As(err, &f) {
		code = f.code
	}
	fmt.Fprintf(stderr, "error: %s\n", err)
	return code
}

// loadCSV opens and parses path. Parse errors are reported as exit code 2,
// I/O errors as exit code 1.
func loadCSV(path string) ([][]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fail(1, err)
	}
	defer file.Close()

	rows, err := readCSV(file)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// readCSV parses CSV without trimming whitespace. Ragged rows are accepted
// because the comparison only looks at one column.
func readCSV(r io.Reader) ([][]string, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1

	rows, err := reader.ReadAll()
	if err != nil {
		var parseErr *csv.ParseError
		if errors.As(err, &parseErr) {
			return nil, fail(2, fmt.Errorf("malformed CSV at line %d, column %d: %v",
				parseErr.Line, parseErr.Column, parseErr.Err))
		}
		return nil, fail(1, err)
	}
	return rows, nil
}

// writeCSV writes rows with the default CSV quoting and "\n" record terminators.
func writeCSV(w io.Writer, rows [][]string) error {
	buffered := bufio.NewWriter(w)
	writer := csv.NewWriter(buffered)
	writer.WriteAll(rows)
	if err := writer.Error(); err != nil {
		return err
	}
	return buffered.Flush()
}
