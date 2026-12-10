# Report layout examples

These JSON files are the canonical report-tree authoring examples. A section's
`template.children[n].props.region` selects its report band. The CLI reads the
original JSON files directly. See the [report-tree contract](../../.specs/REPORT-TREE.md)
for the supported fields, data bindings, grouping, and pagination semantics.

| Layout | Local data fixture | Behavior covered |
| --- | --- | --- |
| `report-header-footer.json` | `data/empty.json` | Standalone report cover and closing pages |
| `report-page-header-footer.json` | `data/empty.json` | Repeated page bands and an explicit break |
| `report-details.json` | `data/customer.json` | Single-record slots arranged in grid and flex |
| `report-list.json` | `data/empty.json` | Static checklist grid |
| `report-group-header-footer.json` | `data/customers.json` | Inferred detail collection and matching group bands |
| `report-combined.json` | `data/customers.json` | Letter paper, cover, page bands, grouped detail, static note and inline closing |
| `report-summary.json` | `data/lines.json` | Repeated detail plus exact report sum |
| `report-nested-groups.json` | `data/customers.json` | Country/city groups, continuation header and count |
| `report-sales-order-confirmation.json` | [Sales Order data](../sales-order-confirmation/) | Order information, repeating table heading and bottom total |

```sh
go run ./cmd/report-worker \
  -layout 'testdata/report samples/report-nested-groups.json' \
  -data 'testdata/report samples/data/customers.json' \
  -format pdf -out "$(mktemp -d)"
```

No API or database is needed. `go test ./...` renders all nine layouts;
`python3 'testdata/report samples/validate_samples.py'` also checks fixture structure.
