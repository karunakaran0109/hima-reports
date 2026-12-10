package application

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func salesFixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "sales-order-confirmation", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestSalesOrderFixtures(t *testing.T) {
	layout := salesFixture(t, "template")
	for _, tc := range []struct {
		file, total string
		rows, pages int
	}{
		{"one-page", "0.30", 2, 1},
		{"multi-page", "517.05", 54, 3},
	} {
		t.Run(tc.file, func(t *testing.T) {
			data := salesFixture(t, tc.file)
			result, err := RenderFixture(layout, data, "pdf")
			if err != nil {
				t.Fatal(err)
			}
			got := string(result)
			withCount := func(s string, want int) {
				t.Helper()
				if n := strings.Count(got, s); n != want {
					t.Errorf("%q appears %d times, want %d", s, n, want)
				}
			}
			withCount("/Type /Page /Parent", tc.pages)
			withCount("Sales Order Confirmation", 1)
			withCount("SO-1042", 1)
			withCount("HIMA  /  SALES OPERATIONS", tc.pages)
			withCount("HIMA Reports | Order confirmation", tc.pages)
			withCount("(Description)", tc.pages)
			withCount("Order total \\(USD\\): "+tc.total, 1)
			for j := 1; j <= tc.rows; j++ {
				withCount(fmt.Sprintf("(DEMO-%03d)", j), 1)
			}
			for j := 1; j <= tc.pages; j++ {
				withCount(fmt.Sprintf("(Page %d of %d)", j, tc.pages), 1)
			}
			if tc.pages > 1 {
				withCount("Warehouse: Central \\(continued\\)", tc.pages-1)
				withCount("Warehouse subtotal Central: 422.80", 1)
				withCount("Warehouse subtotal West: 94.25", 1)
			}
			again, err := RenderFixture(layout, data, "pdf")
			if err != nil || !bytes.Equal(result, again) {
				t.Fatal("rerender differs", err)
			}
		})
	}
}

func TestBandFixtureValidation(t *testing.T) {
	layout := salesFixture(t, "template")
	data := salesFixture(t, "one-page")
	for _, tc := range []struct {
		name, format, match string
		layout, data        []byte
	}{
		{"pdf-only", "csv", "PDF only", layout, data},
		{"unknown band", "pdf", "unknown field", bytes.Replace(layout, []byte(`"pageHeader"`), []byte(`"unknownBand"`), 1), data},
		{"invalid sum field", "pdf", "decimal2", bytes.Replace(layout, []byte(`"sum": "amount"`), []byte(`"sum": "quantity"`), 1), data},
		{"missing row value", "pdf", "non-null scalar", layout, bytes.Replace(data, []byte(`"sku":`), []byte(`"wrong":`), 1)},
		{"precision", "pdf", "two fractional digits", layout, bytes.Replace(data, []byte(`"0.1"`), []byte(`"0.001"`), 1)},
		{"unsupported font glyph", "pdf", "printable ASCII", layout, bytes.Replace(data, []byte("Sample Retail Company"), []byte("Café"), 1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := RenderFixture(tc.layout, tc.data, tc.format)
			if len(got) != 0 || err == nil || !strings.Contains(err.Error(), tc.match) {
				t.Fatalf("got %d bytes and %v; want %q error", len(got), err, tc.match)
			}
		})
	}
}

func TestBandEmptyAndOversizedResults(t *testing.T) {
	layout := salesFixture(t, "template")
	pdf, err := RenderFixture(layout, []byte(`{"data":{"order":{"number":"00","date":"2026-12-09","customer":"A","shipTo":"B","contact":"C"},"lines":[]}}`), "pdf")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"No detail rows", "Order total \\(USD\\): 0.00", "Page 1 of 1"} {
		if !bytes.Contains(pdf, []byte(s)) {
			t.Errorf("missing %q", s)
		}
	}
	if bytes.Contains(pdf, []byte("Warehouse:")) {
		t.Fatal("empty fixture generated an artificial group")
	}
	wide := bytes.Replace(layout, []byte(`"217pt"`), []byte(`"60pt"`), 1)
	data := bytes.Replace(salesFixture(t, "one-page"), []byte("Seal kit"), []byte(strings.Repeat("A", 1024)), 1)
	got, err := RenderFixture(wide, data, "pdf")
	if len(got) != 0 || err == nil || !strings.Contains(err.Error(), "LAYOUT_OVERFLOW") {
		t.Fatalf("oversized row: got %d bytes, %v", len(got), err)
	}
}

func TestBandGroupSortingAndSignedDecimalTotals(t *testing.T) {
	layout := salesFixture(t, "template")
	data := []byte(`{"data":{"order":{"number":"00","date":"2026-12-09","customer":"A","shipTo":"B","contact":"C"},"lines":[
	  {"line":1,"sku":"W-01","description":"Credit","quantity":1,"amount":"-0.30","warehouse":"West"},
	  {"line":2,"sku":"A-02","description":"Charge","quantity":1,"amount":0.10,"warehouse":"Central"},
	  {"line":3,"sku":"A-01","description":"Charge","quantity":1,"amount":"0.20","warehouse":"Central"}]}}`)
	pdf, err := RenderFixture(layout, data, "pdf")
	if err != nil {
		t.Fatal(err)
	}
	current := -1
	for _, s := range []string{"Warehouse: Central", "(A-02)", "(A-01)", "Warehouse subtotal Central: 0.30", "Warehouse: West", "(W-01)", "Warehouse subtotal West: -0.30", "Order total \\(USD\\): 0.00"} {
		i := bytes.Index(pdf, []byte(s))
		if i <= current {
			t.Fatalf("missing or out of order: %q", s)
		}
		current = i
	}
}
