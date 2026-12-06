// Package csvdiff selects CSV rows by the value of a named column.
package csvdiff

import (
	"errors"
	"fmt"
	"strings"
)

// ErrEmptyCSV1 reports that the base CSV has no rows, not even a header.
var ErrEmptyCSV1 = errors.New("csv1 is empty")

// MissingColumnError reports that a column name is absent from a CSV header.
type MissingColumnError struct {
	Name   string
	Header []string
}

func (e *MissingColumnError) Error() string {
	return fmt.Sprintf("column %q not found in header: %s", e.Name, strings.Join(e.Header, ","))
}

// SelectMissing returns base's header followed by every base row whose value in
// the headerName column does not occur in other's headerName column. base's row
// order and duplicate rows are preserved. Rows too short to hold the column
// compare as the empty string. An empty other means every base row is missing.
func SelectMissing(headerName string, base, other [][]string) ([][]string, error) {
	if len(base) == 0 {
		return nil, ErrEmptyCSV1
	}
	header, rows := base[0], base[1:]

	baseIndex, err := headerIndex(headerName, header)
	if err != nil {
		return nil, err
	}
	if len(other) == 0 {
		missing := make([][]string, 0, len(base))
		missing = append(missing, header)
		return append(missing, rows...), nil
	}

	otherIndex, err := headerIndex(headerName, other[0])
	if err != nil {
		return nil, err
	}
	keys := make(map[string]struct{}, len(other)-1)
	for _, row := range other[1:] {
		keys[field(row, otherIndex)] = struct{}{}
	}

	missing := make([][]string, 0, len(rows)+1)
	missing = append(missing, header)
	for _, row := range rows {
		if _, found := keys[field(row, baseIndex)]; !found {
			missing = append(missing, row)
		}
	}
	return missing, nil
}

// headerIndex returns the position of the first column named name.
func headerIndex(name string, header []string) (int, error) {
	for i, column := range header {
		if column == name {
			return i, nil
		}
	}
	return 0, &MissingColumnError{Name: name, Header: header}
}

// field returns row[index], or "" when the row is shorter than index.
func field(row []string, index int) string {
	if index < len(row) {
		return row[index]
	}
	return ""
}
