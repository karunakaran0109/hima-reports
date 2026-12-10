package application

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestCustomerListFormats(t *testing.T) {
	layout, err := os.ReadFile("../../.specs/sample_form_layout.json")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("../../testdata/customers-response.json")
	if err != nil {
		t.Fatal(err)
	}
	csvBytes, err := RenderFixture(layout, data, "csv")
	if err != nil {
		t.Fatal(err)
	}
	records, err := csv.NewReader(bytes.NewReader(csvBytes)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 3 || len(records[0]) != 5 || records[0][0] != "First Name" || records[0][4] != "Status" || records[1][0] != "Ada" {
		t.Fatalf("wrong CSV rows: %v", records)
	}
	if strings.Contains(string(csvBytes), "City") || strings.Contains(string(csvBytes), "customerId") {
		t.Fatal("hidden/identity column exported")
	}
	xlsx, err := RenderFixture(layout, data, "xlsx")
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(xlsx), int64(len(xlsx)))
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, f := range z.File {
		if f.Name == "xl/worksheets/sheet1.xml" {
			found = true
			r, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			buf := new(bytes.Buffer)
			_, _ = buf.ReadFrom(r)
			_ = r.Close()
			if !strings.Contains(buf.String(), "Ada") || strings.Contains(buf.String(), "<t>City</t>") {
				t.Fatal("wrong XLSX projection")
			}
		}
	}
	if !found {
		t.Fatal("missing worksheet")
	}
	pdf, err := RenderFixture(layout, data, "pdf")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF-1.4")) || !bytes.Contains(pdf, []byte("Ada")) {
		t.Fatal("invalid PDF proof output")
	}
}
func TestMalformedEnvelopeAndNoTruncation(t *testing.T) {
	layout, err := os.ReadFile("../../.specs/sample_form_layout.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, input := range []string{`{}`, `{"result":{"items":null,"count":0,"currentPage":1,"pageSize":1,"selectedProps":[],"properties":{}}}`, `{"result":{"items":[],"count":0,"currentPage":1,"pageSize":1,"selectedProps":[]}}`} {
		if _, err := RenderFixture(layout, []byte(input), "csv"); err == nil {
			t.Fatalf("accepted malformed %s", input)
		}
	}
	// A 101-row response proves the reference schema's positional item schemas
	// are not interpreted as a fixed 100-row business constraint.
	items := make([]map[string]any, 101)
	for i := range items {
		items[i] = map[string]any{"firstName": "A", "lastName": "B", "email": "e", "customerType": "t", "status": "s"}
	}
	data, _ := json.Marshal(map[string]any{"result": map[string]any{"items": items, "count": 101, "currentPage": 1, "pageSize": 101, "selectedProps": []any{}, "properties": map[string]any{}}})
	out, err := RenderFixture(layout, data, "csv")
	if err != nil {
		t.Fatal(err)
	}
	records, err := csv.NewReader(bytes.NewReader(out)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 102 {
		t.Fatalf("rows lost: %d", len(records))
	}
}
