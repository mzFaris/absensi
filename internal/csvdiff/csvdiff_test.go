package csvdiff

import (
	"errors"
	"testing"
)

func TestSelectMissing(t *testing.T) {
	base := [][]string{{"id", "name"}, {"1", "A"}, {"2", "B"}, {"3", "C"}}
	other := [][]string{{"id", "name"}, {"2", "B"}, {"4", "D"}}

	t.Run("rows only in csv1", func(t *testing.T) {
		want := [][]string{{"id", "name"}, {"1", "A"}, {"3", "C"}}
		got, err := SelectMissing("id", base, other)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		assertRows(t, "rows only in csv1", want, got)
	})

	t.Run("header order inside rows is irrelevant", func(t *testing.T) {
		otherSwapped := [][]string{{"name", "id"}, {"B", "2"}}
		want := [][]string{{"id", "name"}, {"1", "A"}, {"3", "C"}}
		got, err := SelectMissing("id", base, otherSwapped)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		assertRows(t, "swapped header", want, got)
	})

	t.Run("duplicates preserved", func(t *testing.T) {
		want := [][]string{{"id"}, {"1"}, {"1"}}
		got, err := SelectMissing("id",
			[][]string{{"id"}, {"1"}, {"1"}},
			[][]string{{"id"}, {"2"}})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		assertRows(t, "duplicates preserved", want, got)
	})

	t.Run("empty csv2 means everything is missing", func(t *testing.T) {
		got, err := SelectMissing("id", base, nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		assertRows(t, "empty csv2", base, got)
	})

	t.Run("header-only csv2 means everything is missing", func(t *testing.T) {
		got, err := SelectMissing("id", base, [][]string{{"id"}})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		assertRows(t, "header-only csv2", base, got)
	})

	t.Run("header-only csv1 yields only its header", func(t *testing.T) {
		got, err := SelectMissing("id", [][]string{{"id"}}, other)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		assertRows(t, "header-only csv1", [][]string{{"id"}}, got)
	})

	t.Run("short rows compare as empty", func(t *testing.T) {
		// The third row has no value for "id", so it is the empty key; the
		// other row with a missing "id" also yields "" and hides it.
		got, err := SelectMissing("id",
			[][]string{{"id"}, {"1"}, {}},
			[][]string{{"id"}, {}})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		assertRows(t, "short rows", [][]string{{"id"}, {"1"}}, got)
	})

	t.Run("selecting a later column", func(t *testing.T) {
		got, err := SelectMissing("name",
			[][]string{{"id", "name"}, {"1", "A"}},
			[][]string{{"id", "name"}, {"2", "A"}})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		assertRows(t, "later column", [][]string{{"id", "name"}}, got)
	})
}

func TestSelectMissingErrors(t *testing.T) {
	base := [][]string{{"id", "name"}, {"1", "A"}}
	other := [][]string{{"id", "name"}, {"2", "B"}}

	t.Run("empty csv1", func(t *testing.T) {
		_, err := SelectMissing("id", nil, other)
		if !errors.Is(err, ErrEmptyCSV1) {
			t.Fatalf("want ErrEmptyCSV1, got %v", err)
		}
	})

	t.Run("missing column in csv1", func(t *testing.T) {
		_, err := SelectMissing("nope", base, other)
		var missing *MissingColumnError
		if !errors.As(err, &missing) {
			t.Fatalf("want MissingColumnError, got %v", err)
		}
		if missing.Name != "nope" {
			t.Errorf("Name = %q, want %q", missing.Name, "nope")
		}
		if want := "column \"nope\" not found in header: id,name"; missing.Error() != want {
			t.Errorf("Error() = %q, want %q", missing.Error(), want)
		}
	})

	t.Run("missing column in csv2", func(t *testing.T) {
		_, err := SelectMissing("name", base, [][]string{{"id"}, {"2"}})
		var missing *MissingColumnError
		if !errors.As(err, &missing) {
			t.Fatalf("want MissingColumnError, got %v", err)
		}
		if want := "column \"name\" not found in header: id"; missing.Error() != want {
			t.Errorf("Error() = %q, want %q", missing.Error(), want)
		}
	})

	t.Run("empty csv2 is not an error", func(t *testing.T) {
		if _, err := SelectMissing("name", base, nil); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}

func assertRows(t *testing.T, label string, want, got [][]string) {
	t.Helper()
	if len(want) != len(got) {
		t.Fatalf("%s: got %d rows, want %d\ngot: %v", label, len(got), len(want), got)
	}
	for i := range want {
		if len(want[i]) != len(got[i]) {
			t.Fatalf("%s: row %d: got %d fields, want %d\ngot: %v", label, i, len(got[i]), len(want[i]), got[i])
		}
		for j := range want[i] {
			if want[i][j] != got[i][j] {
				t.Fatalf("%s: row %d field %d: got %q, want %q", label, i, j, got[i][j], want[i][j])
			}
		}
	}
}
