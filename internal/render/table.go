package render

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"hima-reports/internal/compiler"
	"hima-reports/internal/contracts"
)

type Table struct {
	Columns     []compiler.Column
	Rows        [][]string
	Numeric     [][]bool
	Title       string
	Description string
}

// BuildTable binds only declared visible columns. A missing property is an error;
// null is an explicit empty cell under this provisional list profile.
func BuildTable(p compiler.ListPlan, q contracts.QueryResult) (Table, error) {
	t := Table{Columns: p.Columns, Title: p.Title, Description: p.Description}
	for i, row := range q.Items {
		cells := make([]string, len(p.Columns))
		numeric := make([]bool, len(p.Columns))
		for j, c := range p.Columns {
			v, ok := row[c.Key]
			if !ok {
				return Table{}, fmt.Errorf("row %d missing %s", i, c.Key)
			}
			s, err := display(v)
			if err != nil {
				return Table{}, fmt.Errorf("row %d %s: %w", i, c.Key, err)
			}
			cells[j] = s
			_, numeric[j] = v.(json.Number)
		}
		t.Rows = append(t.Rows, cells)
		t.Numeric = append(t.Numeric, numeric)
	}
	return t, nil
}
func display(v any) (string, error) {
	switch x := v.(type) {
	case nil:
		return "", nil
	case string:
		return x, nil
	case bool:
		return strconv.FormatBool(x), nil
	case json.Number:
		return x.String(), nil
	default:
		return "", errors.New("unsupported nested or untyped value")
	}
}

func CSV(t Table) ([]byte, error) {
	var b bytes.Buffer
	w := csv.NewWriter(&b)
	headers := make([]string, len(t.Columns))
	for i, c := range t.Columns {
		headers[i] = c.Label
	}
	if err := w.Write(headers); err != nil {
		return nil, err
	}
	for ri, row := range t.Rows {
		safe := make([]string, len(row))
		for i, v := range row {
			if ri < len(t.Numeric) && i < len(t.Numeric[ri]) && t.Numeric[ri][i] {
				safe[i] = v
			} else {
				safe[i] = neutralizeCSV(v)
			}
		}
		if err := w.Write(safe); err != nil {
			return nil, err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
func neutralizeCSV(s string) string {
	trimmed := strings.TrimLeft(s, " \t\r\n")
	if len(trimmed) > 0 && strings.ContainsRune("=+-@", rune(trimmed[0])) {
		return "'" + s
	}
	return s
}
