package application

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const samples = "../../testdata/report samples/"
const orderData = "../../testdata/sales-order-confirmation/"

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.FromSlash(name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestReportTreeSamples(t *testing.T) {
	for _, tc := range []struct {
		name, data, marker string
		pages              int
	}{
		{"header-footer", "empty", "Closing page", 3},
		{"page-header-footer", "empty", "Follow-up", 2},
		{"details", "customer", "CONTACT-001", 1},
		{"list", "empty", "Match delivered quantities to the order", 1},
		{"group-header-footer", "customers", "CONTACT-055", 6},
		{"combined", "customers", "Review contact details before distribution.", 10},
		{"summary", "lines", "Total: 0.30", 1},
		{"nested-groups", "customers", "Customers: 55", 5},
		{"sales-order-confirmation", "@multi-page", "Order total: 517.05", 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := samples + "data/" + tc.data + ".json"
			if strings.HasPrefix(tc.data, "@") {
				source = orderData + strings.TrimPrefix(tc.data, "@") + ".json"
			}
			pdf, err := RenderFixture(fixture(t, samples+"report-"+tc.name+".json"), fixture(t, source), "pdf")
			if err != nil {
				t.Fatal(err)
			}
			containsCount(t, pdf, "/Type /Page /Parent", tc.pages)
			containsCount(t, pdf, tc.marker, 1)
		})
	}
}

func containsCount(t *testing.T, pdf []byte, s string, want int) {
	t.Helper()
	if n := bytes.Count(pdf, []byte(s)); n != want {
		t.Errorf("%q occurs %d times, want %d", s, n, want)
	}
}

func TestSalesOrderUsesOriginalTemplate(t *testing.T) {
	layout := fixture(t, samples+"report-sales-order-confirmation.json")
	for _, tc := range []struct {
		name, total string
		rows, pages int
	}{{"one-page", "0.30", 2, 1}, {"multi-page", "517.05", 54, 3}} {
		t.Run(tc.name, func(t *testing.T) {
			input := fixture(t, orderData+tc.name+".json")
			pdf, err := RenderFixture(layout, input, "pdf")
			if err != nil {
				t.Fatal(err)
			}
			containsCount(t, pdf, "/Type /Page /Parent", tc.pages)
			containsCount(t, pdf, "(Order information)", 1)
			containsCount(t, pdf, "(Customer: Sample Retail Company)", 1)
			containsCount(t, pdf, "(Item)", tc.pages)
			containsCount(t, pdf, "(Qty)", tc.pages)
			containsCount(t, pdf, "(Amount)", tc.pages)
			containsCount(t, pdf, "(Order total: "+tc.total+")", 1)
			for i := 1; i <= tc.rows; i++ {
				containsCount(t, pdf, fmt.Sprintf("DEMO-%03d", i), 1)
			}
			for i := 1; i <= tc.pages; i++ {
				containsCount(t, pdf, fmt.Sprintf("Page %d of %d", i, tc.pages), 1)
			}
			again, err := RenderFixture(layout, input, "pdf")
			if err != nil || !bytes.Equal(pdf, again) {
				t.Fatal("identical offline inputs gave a different PDF", err)
			}
		})
	}
}

func TestTreeGroupAndPageBandSemantics(t *testing.T) {
	pdf, err := RenderFixture(fixture(t, samples+"report-nested-groups.json"), fixture(t, samples+"data/customers.json"), "pdf")
	if err != nil {
		t.Fatal(err)
	}
	containsCount(t, pdf, "(End of country)", 2)
	containsCount(t, pdf, "(End of city)", 3)
	containsCount(t, pdf, "(City: Toronto)", 1)
	if bytes.Count(pdf, []byte("(Country: Canada)")) <= 1 {
		t.Fatal("repeatOnPage did not repeat the active outer group")
	}
	for i := 1; i <= 55; i++ {
		containsCount(t, pdf, fmt.Sprintf("CONTACT-%03d", i), 1)
	}
	if bytes.Index(pdf, []byte("CONTACT-001")) > bytes.Index(pdf, []byte("CONTACT-055")) {
		t.Fatal("groups are not sorted")
	}
	combined, err := RenderFixture(fixture(t, samples+"report-combined.json"), fixture(t, samples+"data/customers.json"), "pdf")
	if err != nil {
		t.Fatal(err)
	}
	containsCount(t, combined, "/MediaBox [0 0 612.000 792.000]", 10)
	containsCount(t, combined, "(Internal use)", 9)
	containsCount(t, combined, "(End of briefing)", 1)
}

func TestReportTreeRejectsInvalidInputs(t *testing.T) {
	l := fixture(t, samples+"report-sales-order-confirmation.json")
	d := fixture(t, orderData+"one-page.json")
	replace := func(raw []byte, old, new string) []byte { return bytes.Replace(raw, []byte(old), []byte(new), 1) }
	for _, tc := range []struct {
		name, format, want string
		layout, data       []byte
	}{
		{"flat input", "pdf", "unknown field", []byte(`{"schemaVersion":"1.0","bands":{}}`), d},
		{"bad region", "pdf", "unknown region", replace(l, `"region": "summary"`, `"region":"bad"`), d},
		{"bad slot", "pdf", "invalid slot", replace(l, `"field": "customerName"`, `"field":"notDefined"`), d},
		{"unapproved format", "csv", "PDF only", l, d},
		{"missing collection", "pdf", "undeclared source", l, replace(d, `"line": [`, `"wrong": [`)},
		{"precision", "pdf", "exact decimal", l, replace(d, `"0.1"`, `"0.001"`)},
		{"parameter mismatch", "pdf", "parameter", l, replace(d, `"SO-1042"`, `"OTHER"`)},
		{"bad paper", "pdf", "dimensions", replace(l, `"width": 210`, `"width": 44`), d},
		{"wrong nested pair", "pdf", "innermost", replace(fixture(t, samples+"report-nested-groups.json"), `"region": "groupFooter", "reportGroupKeys": ["customer:country", "customer:city"]`, `"region":"groupFooter","reportGroupKeys":["customer:country"]`), fixture(t, samples+"data/customers.json")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := RenderFixture(tc.layout, tc.data, tc.format)
			if len(out) != 0 || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("PDF bytes=%d, err=%v; want %s", len(out), err, tc.want)
			}
		})
	}
}

func TestReportTreeEmptyAndOverflow(t *testing.T) {
	l := fixture(t, samples+"report-sales-order-confirmation.json")
	var input map[string]any
	if err := json.Unmarshal(fixture(t, orderData+"one-page.json"), &input); err != nil {
		t.Fatal(err)
	}
	input["data"].(map[string]any)["line"] = []any{}
	d, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	pdf, err := RenderFixture(l, d, "pdf")
	if err != nil {
		t.Fatal(err)
	}
	containsCount(t, pdf, "(No detail rows)", 1)
	containsCount(t, pdf, "(Order total: 0.00)", 1)
	var layout map[string]any
	if err := json.Unmarshal(l, &layout); err != nil {
		t.Fatal(err)
	}
	paper := layout["template"].(map[string]any)["props"].(map[string]any)["reportPaper"].(map[string]any)
	paper["margins"] = map[string]any{"top": 95, "bottom": 95, "left": 95, "right": 95}
	// Pass document validation but leave insufficient width for the bands.
	paper["margins"].(map[string]any)["right"] = 85
	changed, _ := json.Marshal(layout)
	if out, err := RenderFixture(changed, fixture(t, orderData+"multi-page.json"), "pdf"); len(out) != 0 || err == nil || !strings.Contains(err.Error(), "LAYOUT_OVERFLOW") {
		t.Fatalf("expected bounded overflow, got %d bytes and %v", len(out), err)
	}
}
