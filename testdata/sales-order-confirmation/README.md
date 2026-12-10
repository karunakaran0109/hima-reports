# Offline Sales Order Confirmation

Use Go 1.22 or newer. The worker needs only local files; both data fixtures are synthetic.

```sh
go run ./cmd/report-worker \
  -layout testdata/sales-order-confirmation/template.json \
  -data testdata/sales-order-confirmation/multi-page.json \
  -format pdf -out "$(mktemp -d)"
```

The worker prints the PDF path. Switch to `one-page.json` to produce the short case. The output directory must be private to its owner. Existing list-form CSV, XLSX and PDF commands remain supported.

| Fixture | Expected pages | Lines | Order total |
| --- | ---: | ---: | ---: |
| one-page | 1 | 2 | USD 0.30 |
| multi-page | 3 | 54 | USD 517.05 |

The multipage case has two warehouses. Central crosses two page breaks and prints its USD 422.80 subtotal once. West prints its USD 94.25 subtotal once. The report heading and order metadata print once; the page heading, footer, column labels and page number repeat. Details wrap; a row and its closing totals stay together. Oversized content fails instead of dropping rows or generating blank pages.

## Executable profile

This is the first, PDF-only offline subset of the spec's `band-report-v1`, not the full spec or the illustrative `section/slot/grid` sample syntax. `schemaVersion: "1.0"` selects this path. The template declares A4 portrait, whole-point margins and columns, named bands, text or two-decimal detail columns, and optional single-level grouping by a string field. Document header bindings use `alias.field`. A fixture is an object with a `data` map whose aliases identify the header object and detail row array. Unknown template properties fail validation.

Groups sort by key and preserve source row order within each group. Totals add exact decimal minor units. The fixture supplies line amounts; the engine does not calculate order pricing or silently round values with more than two fractional digits. Empty data yields a one-page report with no groups and a zero report total.

The preview uses printable ASCII and a PDF base font. Unicode/font embedding, additional page sizes, nested groups, richer elements, and production PDF dependency selection remain open. No API, database, queue, or upstream template publication is enabled. The compiler and binder produce a bound document independently of the CLI and PDF output.
