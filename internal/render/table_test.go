package render

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"testing"

	"hima-reports/internal/compiler"
	"hima-reports/internal/contracts"
)

func TestNumericAndFormulaCells(t *testing.T) {
	plan := compiler.ListPlan{Columns: []compiler.Column{{Key: "amount", Label: "Amount"}, {Key: "name", Label: "Name"}}}
	q := contracts.QueryResult{Items: []map[string]any{{"amount": json.Number("-0.100000000000000001"), "name": " =1+1"}}}
	table, err := BuildTable(plan, q)
	if err != nil {
		t.Fatal(err)
	}
	b, err := CSV(table)
	if err != nil {
		t.Fatal(err)
	}
	records, err := csv.NewReader(bytes.NewReader(b)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if records[1][0] != "-0.100000000000000001" || records[1][1] != "' =1+1" {
		t.Fatalf("wrong values: %v", records[1])
	}
}
func TestPDFRejectsLoss(t *testing.T) {
	for _, s := range []string{"José", stringsRepeat("A", 120)} {
		table := Table{Columns: []compiler.Column{{Key: "name", Label: "Name"}}, Rows: [][]string{{s}}, Title: "A"}
		if _, err := PDF(table); err == nil {
			t.Fatalf("PDF silently accepted %q", s)
		}
	}
}
func TestPDFRepeatsHeadersAcrossPages(t *testing.T) {
	table := Table{Columns: []compiler.Column{{Key: "name", Label: "Name"}}, Title: "Customers"}
	for i := 0; i < 50; i++ {
		table.Rows = append(table.Rows, []string{"Customer"})
	}
	b, err := PDF(table)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Count(b, []byte("(Name) Tj")) != 2 {
		t.Fatal("column header not repeated")
	}
	if bytes.Count(b, []byte("(Customer) Tj")) != 50 {
		t.Fatal("rows lost or duplicated")
	}
}
func stringsRepeat(s string, n int) string {
	var b bytes.Buffer
	for i := 0; i < n; i++ {
		b.WriteString(s)
	}
	return b.String()
}
