package bands

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"sort"
	"strings"
)

// Document is a bound report. Renderers consume it without knowing source paths
// or evaluating amounts. A queue worker can bind the same shape from API data.
type Document struct {
	Top, Right, Bottom, Left      int
	Title, PageHeader, PageFooter string
	DocumentHeader                []string
	DocumentFooter                string
	PageNumber, RepeatGroupHeader bool
	Columns                       []BoundColumn
	Groups                        []Group
}
type BoundColumn struct {
	Width        int
	Label        string
	RightAligned bool
}
type Group struct {
	Header, Footer string
	Rows           [][]string
}
type record struct {
	key     string
	cells   []string
	amounts map[string]*big.Int
}

// Bind consumes the offline equivalent of the report's named source results.
func (p Plan) Bind(raw []byte) (Document, error) {
	var input struct {
		Data map[string]json.RawMessage `json:"data"`
	}
	if err := decode(raw, &input); err != nil {
		return Document{}, err
	}
	if input.Data == nil {
		return Document{}, errors.New("fixture must contain a data object")
	}
	t, b := p.source, p.source.Bands
	d := Document{Top: p.Top, Right: p.Right, Bottom: p.Bottom, Left: p.Left, Title: t.Name,
		PageHeader: b.PageHeader, PageFooter: b.PageFooter.Text, PageNumber: b.PageFooter.PageNumber}
	for i, c := range b.Detail.Columns {
		d.Columns = append(d.Columns, BoundColumn{Width: p.columnWidths[i], Label: c.Label, RightAligned: c.Format == "decimal2"})
	}
	for _, l := range b.DocumentHeader {
		value := l.Text
		if l.Field != "" {
			alias, field, _ := strings.Cut(l.Field, ".")
			var row map[string]any
			if err := decode(input.Data[alias], &row); err != nil {
				return Document{}, fmt.Errorf("header source %q: %w", alias, err)
			}
			s, err := scalar(row[field])
			if err != nil {
				return Document{}, fmt.Errorf("header field %q: %w", l.Field, err)
			}
			value += s
		}
		d.DocumentHeader = append(d.DocumentHeader, value)
	}
	var source []map[string]any
	if err := decode(input.Data[b.Detail.Collection], &source); err != nil {
		return Document{}, fmt.Errorf("detail source %q: %w", b.Detail.Collection, err)
	}
	if source == nil || len(source) > maxRows {
		return Document{}, fmt.Errorf("detail source must be an array of at most %d rows", maxRows)
	}
	var records []record
	var reportSum big.Int
	for i, row := range source {
		r := record{amounts: map[string]*big.Int{}}
		if b.GroupHeader != nil {
			var ok bool
			r.key, ok = row[b.GroupHeader.Field].(string)
			if !ok || strings.TrimSpace(r.key) == "" || len(r.key) > MaxCellBytes {
				return Document{}, fmt.Errorf("row %d: group key must be a non-empty bounded string", i+1)
			}
		}
		for _, c := range b.Detail.Columns {
			var s string
			var err error
			if c.Format == "decimal2" {
				var amt *big.Int
				amt, err = cents(row[c.Field])
				if err == nil {
					s, r.amounts[c.Field] = displayCents(amt), amt
					if b.DocumentFooter != nil && b.DocumentFooter.Sum == c.Field {
						reportSum.Add(&reportSum, amt)
					}
				}
			} else {
				s, err = scalar(row[c.Field])
			}
			if err != nil {
				return Document{}, fmt.Errorf("row %d, field %q: %w", i+1, c.Field, err)
			}
			r.cells = append(r.cells, s)
		}
		records = append(records, r)
	}
	if b.GroupHeader != nil {
		d.RepeatGroupHeader = b.GroupHeader.RepeatOnPage
		sort.SliceStable(records, func(i, j int) bool { return records[i].key < records[j].key })
	}
	for start := 0; start < len(records); {
		key := records[start].key
		end := start
		var amount big.Int
		g := Group{}
		if b.GroupHeader != nil {
			g.Header = b.GroupHeader.Label + " " + key
		}
		for end < len(records) && records[end].key == key {
			g.Rows = append(g.Rows, records[end].cells)
			if b.GroupFooter != nil {
				amount.Add(&amount, records[end].amounts[b.GroupFooter.Sum])
			}
			end++
		}
		if b.GroupFooter != nil {
			g.Footer = b.GroupFooter.Label + " " + key + ": " + displayCents(&amount)
		}
		d.Groups = append(d.Groups, g)
		start = end
	}
	if b.DocumentFooter != nil {
		d.DocumentFooter = b.DocumentFooter.Label + " " + displayCents(&reportSum)
	}
	return d, nil
}

func scalar(v any) (string, error) {
	var s string
	switch x := v.(type) {
	case string:
		s = x
	case json.Number:
		s = x.String()
	case bool:
		if x {
			s = "true"
		} else {
			s = "false"
		}
	default:
		return "", errors.New("expected a non-null scalar")
	}
	if len(s) > MaxCellBytes {
		return "", errors.New("text exceeds the fixture limit")
	}
	return s, nil
}

var exactDecimal = regexp.MustCompile(`^-?(0|[1-9][0-9]{0,15})(\.[0-9]{1,2})?$`)

func cents(v any) (*big.Int, error) {
	s, err := scalar(v)
	if err != nil || !exactDecimal.MatchString(s) {
		return nil, errors.New("expected an exact decimal with up to two fractional digits")
	}
	whole, frac, _ := strings.Cut(s, ".")
	n, _ := new(big.Int).SetString(whole+frac+strings.Repeat("0", 2-len(frac)), 10)
	return n, nil
}

func displayCents(n *big.Int) string {
	s := new(big.Int).Abs(n).String()
	if len(s) < 3 {
		s = strings.Repeat("0", 3-len(s)) + s
	}
	if n.Sign() < 0 {
		s = "-" + s
	}
	return s[:len(s)-2] + "." + s[len(s)-2:]
}
