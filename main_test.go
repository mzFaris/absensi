package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadCSV(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  [][]string
	}{
		{
			name:  "quoted comma",
			input: "a,b\n1,\"x,y\"\n",
			want:  [][]string{{"a", "b"}, {"1", "x,y"}},
		},
		{
			name:  "escaped quote",
			input: "a,b\n\"he said \"\"hi\"\"\",z\n",
			want:  [][]string{{"a", "b"}, {`he said "hi"`, "z"}},
		},
		{
			name:  "quoted newline",
			input: "a,b\n\"line1\nline2\",x\n",
			want:  [][]string{{"a", "b"}, {"line1\nline2", "x"}},
		},
		{
			name:  "crlf",
			input: "a,b\r\n1,2\r\n",
			want:  [][]string{{"a", "b"}, {"1", "2"}},
		},
		{
			name:  "empty fields",
			input: "a,,c\n,b,\n",
			want:  [][]string{{"a", "", "c"}, {"", "b", ""}},
		},
		{
			name:  "whitespace is preserved",
			input: "a,b\n 1 ,\t2\t\n",
			want:  [][]string{{"a", "b"}, {" 1 ", "\t2\t"}},
		},
		{
			name:  "ragged rows",
			input: "a,b\n1\n1,2,3\n",
			want:  [][]string{{"a", "b"}, {"1"}, {"1", "2", "3"}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := readCSV(strings.NewReader(test.input))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			assertRows(t, test.want, got)
		})
	}
}

func TestReadCSVMalformed(t *testing.T) {
	_, err := readCSV(strings.NewReader("a,b\n1,\"unterminated\n"))
	if err == nil {
		t.Fatal("expected an error")
	}
	if code := report(&bytes.Buffer{}, err); code != 2 {
		t.Errorf("exit code = %d, want 2", code)
	}
}

func TestWriteCSVRoundTrip(t *testing.T) {
	input := [][]string{
		{"id", "note"},
		{"1", "a,b", `quoted "text"`},
		{"2", "line1\nline2", ""},
		{"3", " padded ", "\t"},
	}

	var buffer bytes.Buffer
	if err := writeCSV(&buffer, input); err != nil {
		t.Fatalf("writeCSV: %v", err)
	}
	got, err := readCSV(&buffer)
	if err != nil {
		t.Fatalf("readCSV: %v", err)
	}
	assertRows(t, input, got)
}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) string {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
		return path
	}

	a := write("a.csv", "id,name,dept\n1,Alice,Eng\n2,Bob,Sales\n3,\"Carol, Jr.\",Eng\n")
	b := write("b.csv", "id,name\n2,Bob\n4,Dave\n")
	bHeaderOnly := write("b-header-only.csv", "id,name\n")
	aEmpty := write("a-empty.csv", "")
	malformed := write("malformed.csv", "id\n1,\"oops\n")

	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantOut    string
		wantErrSub string
	}{
		{
			name:     "rows only in csv1",
			args:     []string{"id", a, b},
			wantCode: 0,
			wantOut:  "id,name,dept\n1,Alice,Eng\n3,\"Carol, Jr.\",Eng\n",
		},
		{
			name:     "header-only csv2",
			args:     []string{"id", a, bHeaderOnly},
			wantCode: 0,
			wantOut:  "id,name,dept\n1,Alice,Eng\n2,Bob,Sales\n3,\"Carol, Jr.\",Eng\n",
		},
		{
			name:       "missing column",
			args:       []string{"nope", a, b},
			wantCode:   2,
			wantErrSub: `error: column "nope" not found in header: id,name,dept` + "\n",
		},
		{
			name:       "empty csv1",
			args:       []string{"id", aEmpty, b},
			wantCode:   2,
			wantErrSub: "error: csv1 is empty\n",
		},
		{
			name:       "missing file",
			args:       []string{"id", filepath.Join(dir, "absent.csv"), b},
			wantCode:   1,
			wantErrSub: "absent.csv",
		},
		{
			name:       "malformed csv",
			args:       []string{"id", malformed, b},
			wantCode:   2,
			wantErrSub: "error: malformed CSV at line",
		},
		{
			name:       "usage",
			args:       []string{"id"},
			wantCode:   2,
			wantErrSub: usage + "\n",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(test.args, &stdout, &stderr)
			if code != test.wantCode {
				t.Errorf("exit code = %d, want %d (stderr: %q)", code, test.wantCode, stderr.String())
			}
			if got := stdout.String(); got != test.wantOut {
				t.Errorf("stdout = %q, want %q", got, test.wantOut)
			}
			if test.wantErrSub != "" && !strings.Contains(stderr.String(), test.wantErrSub) {
				t.Errorf("stderr = %q, want it to contain %q", stderr.String(), test.wantErrSub)
			}
			if test.wantErrSub == "" && stderr.Len() != 0 {
				t.Errorf("stderr = %q, want empty", stderr.String())
			}
		})
	}
}

func assertRows(t *testing.T, want, got [][]string) {
	t.Helper()
	if len(want) != len(got) {
		t.Fatalf("got %d rows, want %d\ngot: %v", len(got), len(want), got)
	}
	for i := range want {
		if len(want[i]) != len(got[i]) {
			t.Fatalf("row %d: got %d fields, want %d\ngot: %v", i, len(got[i]), len(want[i]), got[i])
		}
		for j := range want[i] {
			if want[i][j] != got[i][j] {
				t.Fatalf("row %d field %d: got %q, want %q", i, j, got[i][j], want[i][j])
			}
		}
	}
}
