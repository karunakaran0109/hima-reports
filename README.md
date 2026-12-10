# Hima Reports

A Go reporting engine in early implementation. The [requirements](.specs/SPEC.md), [PRD](_bmad-output/planning-artifacts/prds/prd-hima-reports-2026-09-26/prd.md), [implementation architecture](_bmad-output/planning-artifacts/architecture/architecture-hima-reports-2026-10-21/ARCHITECTURE-SPINE.md), and [epics and stories](_bmad-output/planning-artifacts/epics.md) remain draft planning sources.

The current executable path is an **offline development slice** for the supplied `customers-list` form. It validates the supported flex/list profile, parses the documented `result.items` query envelope without converting decimals to binary floating point, binds only the five visible columns, and produces CSV, XLSX, or a bounded ASCII PDF proof. The PDF proof repeats table headers on page continuation and fails on unsupported glyphs or overlong cells. XLSX currently writes every cell as text, preserving exact characters; typed numeric cells and full export projections remain future work.

```sh
CGO_ENABLED=0 GOCACHE=/private/tmp/hima-go-cache go test ./...
CGO_ENABLED=0 GOCACHE=/private/tmp/hima-go-cache go run ./cmd/report-worker \
  -layout .specs/sample_form_layout.json \
  -data testdata/customers-response.json \
  -format csv -out /private/tmp/hima-report-demo
```

Use `-format pdf` or `-format xlsx` for the other fixture outputs. The worker prints the absolute output path. `cmd/report-api` exposes development health and capability endpoints on loopback only; it does not accept real report requests. The `upstream` adapter implements exact `GET /forms/{name}` and `POST /api/{name}/query` paths with configured `x-account` and redirects disabled, but is not wired to a public ingress while destination, identity, tenant binding and completeness decisions remain open.


## Offline report-tree PDF milestone

The same worker can render a [Sales Order Confirmation](testdata/sales-order-confirmation/README.md)
from the original report-tree template JSON and local data. The renderer chooses section bands
from `template.children[].props.region`; it does not accept a flat `bands` object.
The [nine report examples](testdata/report%20samples/README.md) cover page bands, nested groups,
repeated column headings, exact decimal totals, and page numbering.
See the [report-tree JSON contract](.specs/REPORT-TREE.md). This path is PDF-only and does not
enable live APIs or a queue.

This slice does **not** complete the production queue, authorization, template publication, multi-source orchestration, live Sales Order generation, rich PDF, output retention, cancellation, preview, branding, retries or idempotency. It does not make completeness guarantees from the supplied response schema. See G1–G6 in the architecture and the story dependencies before enabling real integrations. The installed Go compiler reports 1.22.0, so `go.mod` targets that available toolchain; the later proposed pin needs verification before production bootstrap.
