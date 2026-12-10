# Offline Sales Order Confirmation

Use the unchanged [Sales Order report-tree sample](../report%20samples/report-sales-order-confirmation.json)
as the template. The two synthetic fixtures here supply the `order` singleton and
`line` collection it declares.

```sh
go run ./cmd/report-worker \
  -layout 'testdata/report samples/report-sales-order-confirmation.json' \
  -data testdata/sales-order-confirmation/multi-page.json \
  -format pdf -out "$(mktemp -d)"
```

The worker prints the PDF path. The output directory must be private to its
owner. Switch to `one-page.json` for the short case.

| Fixture | Expected pages | Lines | Order total |
| --- | ---: | ---: | ---: |
| one-page | 1 | 2 | 0.30 |
| multi-page | 3 | 54 | 517.05 |

The original layout defines an order-information header, a detail table, one
summary, and a page footer. Column headings repeat, each order line appears once,
and the total appears once. Warehouse grouping is exercised separately by the
[original group samples](../report%20samples/README.md); it is not added to the
Sales Order sample layout.
