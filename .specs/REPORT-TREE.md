# Report-tree JSON contract (offline PDF)

The JSON files in [testdata/report samples](../testdata/report%20samples/) are the
canonical authoring examples. The template sent by the form API will use this
same tree. Bands are **internal rendering concepts**; a top-level `bands`
object is not an accepted template. This contract governs the current offline
implementation and supersedes earlier draft flat-band input examples.

## Form and tree

A form has `type: "report"`, `mode: "report"`, `name`, `title`, `description`,
`version`, `models`, `fields`, `inputVariables`, and `template` as in the samples.
The `template` root is a column `flex`; its children are ordered `section` nodes.
Use `template.children[n].props.region` to select the section's role:

| Region | Placement and repetition |
| --- | --- |
| Omitted or `detail` | Inline section in document order; one per row with `reportCollection`, otherwise rendered once. |
| `reportHeader`, `reportFooter` | At most one of each; once, inline by default. `reportPlacement: "separate"` uses a standalone first or last page. |
| `pageHeader`, `pageFooter` | At most one of each; repeated on body pages with reserved space. When a page footer is defined, page numbering counts all physical pages, including standalone pages. |
| `groupHeader`, `groupFooter` | Paired around a grouped detail section. Use the ordered `reportGroupKeys` path of `alias:property` strings; a footer without a key path closes the innermost open group. |
| `summary` | A once-only, inline section; use slots to show an aggregate. |

`reportBreakBefore: true` starts an ordinary detail section on a new page without
creating an extra blank page. Standalone pages do not include body page bands.
Nested group headers extend the preceding key path; the grouped detail uses
that alias explicitly, or inherits it. Keys must be nonblank strings. Groups
are sorted ascending by the key path and equal keys retain source row order.
`reportRepeatOnPage: true` repeats only the active group header when continuing
that group. The group's final row and closing bands are kept together.

- `slot.field` names a declared entry in `fields`. A read-only
  `binding.modelAlias` and `binding.property` select a value; `label` fields are
  literal text. Date fields require `YYYY-MM-DD`.
- `grid` uses equally sized columns. Nested `flex` uses row or column flow.
  A gap such as `8px` is converted at 96 px per inch.
- A `list` is the sole child of its repeating detail section. Its table model
  must match `reportCollection`. Visible `columns[].key` entries reference fields
  bound to that collection. `reportRepeatColumnHeader` controls continuation
  headings. Numeric columns are right aligned.
- `fields.*.aggregate` supports exact-decimal `sum` or whole-row `count`.
  `scope: "report"` evaluates the complete source collection. `scope: "group"`
  evaluates the current group in that model's group header/footer. Sums use
  exact minor units, not floating point or silent rounding. An empty array
  has no groups; a report sum over it is `0.00`.
- `template.props.reportPaper` selects A4 (`a4`) or US Letter (`letter`).
  Dimensions and margins are millimetres; dimensions must agree with the
  named size. Unsupported tags, unknown properties, inconsistent group paths,
  missing bindings and invalid geometry fail rather than dropping content.

## Local data files

The layout and the data are separate JSON files. The `data` object keys match
declared model aliases. Use an object for a singleton and an array of objects
for repeated details and aggregations. A template's required string
`inputVariables` must be present in `parameters` and match their bound singleton
properties. The CLI does not query or filter those rows: the fixture represents
the complete result selected for that request.

```json
{
  "parameters": { "orderId": "SO-1042" },
  "data": {
    "order": {
      "orderId": "SO-1042",
      "customerName": "Sample Retail Company",
      "customerAddress": "42 Market Street",
      "customerContact": "purchasing@example.com",
      "orderDate": "2026-12-09"
    },
    "line": [{ "item": "DEMO-001 Seal kit", "quantity": 1, "lineTotal": "0.10" }]
  }
}
```

This is a bounded ASCII/base-font PDF slice. It does not implement rich
elements, Unicode font embedding, live APIs, publication, or a queue.
The legacy customer-list fixture and its CSV, XLSX, and PDF commands are
unchanged. The CLI cannot select CSV or XLSX for these report trees.
