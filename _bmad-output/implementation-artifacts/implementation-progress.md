# Implementation progress — 2026-10-21

> **Later decision:** The user selected the original samples as the executable [report-tree contract](../../.specs/REPORT-TREE.md). The offline PDF implementation now accepts them directly. The text below records the earlier state.


The request to implement the epics has started. The current code is a tested offline development slice, not a deployed or production-ready reporting engine. This status distinguishes code evidence from pending product and integration gates.

| Story area | Implemented now | Remaining for story completion |
| --- | --- | --- |
| 1.1 bootstrap | Go module; API and worker commands; separated contracts/compiler/render/application/adapters; build and test checks | Verified production toolchain pin, real configuration and composition roots |
| 1.3 contracts | Strict render/preview submission shape; result envelope parser preserving JSON numbers; customer-list normalization | Versioned full schemas, real API fixtures, source completeness and shared Value/ReportPlan contracts |
| 2.2 submission | Transport-independent request-shape decoder; development API explicitly disables live submission | Durable receipts, queue, trusted context, validation and discovery |
| 3.1 upstream transport | Exact form GET and query POST paths with configured x-account, response caps and no redirects; mock transport test | G1 egress controls and G3 real source/tenant evidence before wiring |
| 3.3 layout | Supplied flex/list profile compiles into visible ordered columns; unsupported tree shape and extra top/list properties fail | Band layout, full nodes, validated spacing/status behavior and full publication lifecycle |
| 4.2 query | Required result envelope fields and item objects; null/shape errors; no auto traversal | Model-specific contracts and completeness proof; no live registration |
| 5.2, 5.5, 5.6 | Fixture CSV, XLSX and basic multipage PDF proof with repeated headers and no silent row truncation; exact JSON decimals preserved as CSV text/XLSX strings | G4 value policies; rich PDF/font/element support; typed XLSX numbers, full projections and G5 vendor evidence |
| 6.1 local output | Offline private directory and unique file creation | Fenced upload intents, durable publication, retention, authorized downloads and recovery |
| 7.3 capability discovery | Local development endpoint reports fixture formats and disabled live submission | Versioned public capability contract and all selected MVP features |

Unimplemented MVP work includes E2 durable queue/identity/job lifecycle, E3 publication/branding, E4 multi-source orchestration/retries, E5 Sales Order/rich layout, E6 production storage/recovery/retention, E7 preview/sync/idempotency/cancellation, and E8 operational qualification. G1–G6 remain open; no owner approval is inferred from the code or tests.

Verification: `CGO_ENABLED=0 GOCACHE=/private/tmp/hima-go-cache GOPATH=/private/tmp/hima-gopath go test ./...` and `go vet ./...` passed using the installed Go 1.22.0 toolchain. The fixture worker produced CSV, XLSX and PDF. XLSX archive integrity and basic PDF structure were checked. The macOS Go/SDK combination required `CGO_ENABLED=0`; the default user Go build cache is outside the writable sandbox, so these commands use a temporary cache. No real upstream network, database or workload test was run.

The next independent code work is the central typed Value contract and report plan fixtures. Real submission/queue design depends on the user's pending choice of authenticated API versus direct queue publication and the remaining G1 identity decisions. See [epics](../planning-artifacts/epics.md) for complete dependencies.
