---
title: Hima Reports — Epics and Stories
status: draft
created: 2026-10-21
planning_basis: Draft PRD and implementation architecture
implementation_status: partial
---

# Hima Reports — Epics and Stories

This backlog turns the current requirements and architecture into implementable increments. It does not approve their proposed policies or claim any implementation, test result, estimate, or release readiness. All stories start **planned**; gates below block the affected integration or behavior until a named owner records the decision and evidence. Work against isolated fixtures may proceed. This document was prepared directly from repository artifacts without running a planning skill.

## Sources and precedence

- [PRD](prds/prd-hima-reports-2026-09-26/prd.md), including FR-1–FR-15, NFR-1–NFR-7, assumptions A-1–A-13 and PA-01–PA-08.
- [Implementation architecture](architecture/architecture-hima-reports-2026-10-21/ARCHITECTURE-SPINE.md), including AD-1–AD-16 and G1–G6.
- [Spec](../../.specs/SPEC.md), especially §2 and §23, including AC-01–AC-17.
- [API reference](../../.specs/api_swagger.json), [query response schema](../../.specs/query_response_schema.json), and [customer-list layout](../../.specs/sample_form_layout.json).
- [Historical findings](../reviews/spec-review-2026-09-23.md) and [gap dispositions](../forge/reporting-spec-gaps/gap-coverage.md) are context, not evidence that addressed gaps remain open.

Latest explicit user decisions take precedence. Confirmed MVP: internal applications, Go, JSON layouts, multiple REST data sources, PDF/XLSX/CSV, configurable local files, queue submission, sync/async, preview, branding, cancellation, retries and client idempotency. Fetch layouts with GET /forms/{name}; fetch data with POST /api/{name}/query and parse result.items plus its required metadata. Both use trusted x-account configuration. Automatic API pagination is deferred; PDF pagination remains required. Default output retention is 24 hours, configurable per tenant.

Deferred: completion callbacks, database report-source connectors, SFTP/online output backends, additional queue providers, uploaded fonts and visual designer. Preserve ports for future providers; do not implement them in this backlog. Fragments, locale expansion, JSON-path errors and distributed tracing remain unselected. Full band/element support and invoice/purchase-order/pick-list examples are retained source requirements, not silently removed; product must confirm their first-release scope.

PostgreSQL metadata/queue, API-only downloads, own-job permissions, local publication, sample-only preview, numeric defaults and single-host deployment are **architecture proposals**. A story describing them inherits that status until its gate closes. PostgreSQL metadata does not constitute a database report-source connector. Version pins in the architecture are starting proposals and require verification when bootstrapping.

## Decision and evidence gates

Owner names are unassigned. The role below must record an approved profile or evidence; completing a technical spike alone does not approve a product decision. If a gate changes the architecture, reconcile affected contracts and stories before implementation continues.

| Gate | Accountable role | Required result | Blocked boundary |
| --- | --- | --- | --- |
| G1 | Integration/security + application owner | Identity/tenant mapping, enqueue route and polling, permissions, trusted upstream account isolation, local custody/download policy | Real ingress, registered upstream access and downloads |
| G2 | Template/compiler + product owner | GET transport fixture, local publication ownership, tree/band mapping, versioned central contracts and Sales Order layout/data fixture | Live publication and Sales Order implementation |
| G3 | Source owner | Real per-model records, filter grammar, count semantics, bounded completeness proof and POST replay safety | Live query registration; no pagination workaround |
| G4 | Product + value-contract owner | Numeric/null/rounding/group/empty/language profile, roles, retention/retry/idempotency policy windows | Financial correctness and customer-visible policy commitments |
| G5 | Rendering owner | Library/version/license/font decision with PDF, scanner, HTML, XLSX/CSV and determinism evidence | Production vendor bindings and full export acceptance |
| G6 | Operations + product owner | Topology/scaling reconciliation, measured workload/SLOs, quotas, volume recovery, RTO/RPO, cleanup/audit settings | Production rollout and capacity claims |

Gate evidence must distinguish passed tests, accepted decisions and unresolved items. Pending decisions remain pending; no elapsed-time approval.

## Epic outcomes and order

| Epic | Outcome | Main predecessors |
| --- | --- | --- |
| E1 | Shared contracts and evidence permit consistent implementation | None |
| E2 | Authorized applications submit durable jobs and discover outcomes | E1 contracts; G1/G4 |
| E3 | Operators import and publish immutable report definitions and tenant branding | E1 contracts; G1/G2 |
| E4 | Reports acquire validated, complete, reproducible API data | E1/E3 contracts; G3/G4 |
| E5 | Applications receive correct PDF, XLSX and CSV content | E1/E3/E4; G2/G4/G5 |
| E6 | Applications safely retrieve local outputs across failures and expiry | E2/E5; G1/G4 |
| E7 | Applications preview, wait synchronously and discover supported behavior | E2/E3/E5/E6 |
| E8 | Operators can release, recover and measure the service | Integrated epics; G6 |

Dependencies on individual stories below are authoritative; epic order is a reading guide, not a requirement to finish every epic before starting the next. E1 is intentionally enabling work; the first business slice is a queued customer-list PDF, followed by Sales Order and tabular outputs. There are no calendar or effort estimates without team capacity and gate decisions.

## Stories

Each numbered criterion is a testable obligation, not a result already observed. Gate tasks are evidence/decision work; other stories deliver code plus relevant automated checks and operator/integration documentation. Candidate-policy criteria are conditional on ratification of the cited gate.

### Epic E1 — Shared contracts and feasibility

#### Story 1.1 — Bootstrap the modular Go service

As a developer, I want a runnable module with explicit core and adapter boundaries, so that later features share one implementation.

**Dependencies / gates:** None.  
**Traceability:** AD-1/15; NFR-7.

**Acceptance criteria**

1. Given a clean checkout and verified toolchain/dependency pins, when documented setup and checks run, then the API and worker entry points build and a smoke invocation exits successfully without production credentials.
2. Given the architecture package layout, when dependency checks run, then domain/application contracts do not import transport, database or renderer vendor packages; composition roots wire test adapters.
3. Given dev/test configuration, when processes start, then separate database/storage settings and missing required configuration are validated; no floating production image tags are introduced.

#### Story 1.2 — Resolve integration and business-policy gates

As a product and integration owner, I want recorded G1/G4 decisions and fixtures, so that implementers do not invent permissions or monetary policies.

**Dependencies / gates:** None.  
**Traceability:** G1/G4; FR-9/13/14/15; AC-01/02/03/13/14.

**Acceptance criteria**

1. Given the current assumptions, when owners decide ingress, polling, identity, account binding and local-file custody, then each decision records its owner, status and contract impact; unresolved items continue blocking real integration.
2. Given monetary, null, empty and language examples, when a value profile is approved, then expected values/errors include rounding stage/mode, overflow, grouping, empty aggregates and missing glyph behavior.
3. Given retry, cancellation, retention and deduplication cases, when policies are approved, then scopes, expiry/window behavior, retry eligibility and budgets are explicit; the 24-hour configurable output default is preserved.

#### Story 1.3 — Freeze versioned contracts and API evidence

As a integration developer, I want canonical schemas and representative fixtures, so that adapters agree on layout, data and submission semantics.

**Dependencies / gates:** 1.1; G2/G3 owner input.  
**Traceability:** G2/G3; AD-3/6/7/8/10/14; PA-01/05/07/08.

**Acceptance criteria**

1. Given the supplied JSON references and real API fixtures, when contracts are published, then SubmitReport, PreviewDefinition, ReportDefinition, ReportPlan, SourceResult, QueryResultEnvelope, Value and safe Error schemas have versions and valid/invalid fixtures.
2. Given both layout input profiles, when compiler owners document mapping, then a concrete Sales Order and customer list fixture define expected bands, fields, visible columns and version semantics; GET wrapper assumptions are verified rather than guessed.
3. Given real customer/order query responses, when source owners approve registration profiles, then filter syntax, row contracts, metadata/count meaning, bounded completeness and POST replay safety are evidenced; unknown semantics remain blocked with no automatic paging.

#### Story 1.4 — Prove rendering feasibility and select dependencies

As a rendering owner, I want measured candidate evidence before library binding, so that the full output contract can be supported.

**Dependencies / gates:** 1.1, 1.3; G4 presentation profile.  
**Traceability:** G5; AD-10/11; NFR-2/3; AC-06/08/09.

**Acceptance criteria**

1. Given candidate libraries and built-in fonts, when evaluated, then versions, licenses, maintenance/security evidence and reproducible installation pins are recorded without claiming a selection before evidence exists.
2. Given representative fixtures, when proof runs execute, then evidence covers Unicode measurement, multipage repeated headers, oversized nodes, inert HTML, independent barcode/QR decoding and exact XLSX/CSV values.
3. Given identical pinned inputs, when repeated exports run, then byte comparisons and semantic comparisons are recorded separately; any unmet determinism requirement blocks that claim and triggers owner reconciliation.

### Epic E2 — Durable, authorized requests

#### Story 2.1 — Enforce trusted tenant and caller context

As a internal application, I want tenant-bound authenticated access, so that other applications cannot spoof my account.

**Dependencies / gates:** 1.1, 1.2, 1.3; G1.  
**Traceability:** FR-14; NFR-1; AD-2; AC-01.

**Acceptance criteria**

1. Given forged body/header tenant identifiers, when HTTP or queue ingress handles them, then only provisioned identity creates TrustedContext and invalid identity is rejected before resource lookup.
2. Given two tenants and two callers, when accessing templates, assets, receipts, jobs or outputs, then approved permission rules apply and cross-tenant identifiers are indistinguishable from missing resources.
3. Given pooled database access and tenant-scoped caches, when callers alternate, then no tenant context leaks; tenant identity participates in child relations and uniqueness constraints.

#### Story 2.2 — Accept durable queue and HTTP submissions

As a internal application, I want a durable receipt for each report request, so that I can discover rejection or acceptance after disconnects.

**Dependencies / gates:** 2.1, 1.3; G1 queue decision.  
**Traceability:** FR-6/11; AD-3; PA-02.

**Acceptance criteria**

1. Given valid render/preview variants, when the chosen ingress receives them, then durable receipts correlate by clientRequestId and only validated requests become jobs; unknown fields, arbitrary URLs/paths/account overrides and mixed variants are rejected.
2. Given malformed or unsupported queue requests, when consumed, then a sanitized rejected receipt is discoverable and no poison-message retry loop or execution occurs.
3. Given the proposed PostgreSQL enqueue adapter is approved, when a producer tries direct writes or identity spoofing, then permissions deny them; durable polling discovers work after restart without relying on notifications. Alternate adapters must pass the same acceptance contract.

#### Story 2.3 — Deduplicate client requests atomically

As a internal application, I want safe repeat submissions across transports, so that network retries do not create new reports.

**Dependencies / gates:** 2.2; G4.  
**Traceability:** FR-15; AD-5; AC-13; PA-04.

**Acceptance criteria**

1. Given concurrent equivalent HTTP/queue requests with one scoped key, when accepted, then one job is enqueued and correlation aliases attach atomically; canonical hashes preserve omitted/null and array-order distinctions without floating-point conversion.
2. Given a retained key or correlation ID, when changed content is submitted, then it conflicts; a new correlation ID with the same key/hash returns the original receipt/job.
3. Given failed, cancelled, expired or rejected outcomes, when keys are replayed inside the approved window, then no regeneration occurs; tombstones and documented key-window expiry govern reuse.

#### Story 2.4 — Claim jobs with leases and expose safe status

As a internal application, I want durable status despite competing workers, so that I can track a report without duplicate execution outcomes.

**Dependencies / gates:** 2.2, 2.3.  
**Traceability:** FR-12; AD-4/13; AC-11; NFR-5/6.

**Acceptance criteria**

1. Given eligible queued jobs, when workers compete, then short transactions assign a monotonically increasing lease token and one state owner guards every mutation; network/render calls hold no database transaction.
2. Given stale heartbeats or completion writes, when the token no longer matches, then writes fail; retryable attempts return to queued with nextEligibleAt/resumePhase rather than passing through terminal failed.
3. Given an authorized status lookup, when a job progresses, then its state, correlation and safe error are returned without raw data; completed/failed/cancelled remain terminal and availability is separate.

#### Story 2.5 — Cancel queued and active work consistently

As a internal application, I want cancellation with a definite result, so that unwanted reports stop consuming resources or publishing.

**Dependencies / gates:** 2.4.  
**Traceability:** FR-15; AD-4/5; AC-12; PA-04.

**Acceptance criteria**

1. Given queued or backoff work, when cancelled, then it becomes cancelled immediately and cannot be claimed; repeated cancellation is idempotent.
2. Given running/uploading work, when cancellation races completion under the job lock, then exactly one outcome wins; a winning cancellation prevents publication, new source calls and retries.
3. Given a crash during cancel_requested, when recovery runs, then the job terminates and attempt artifacts become cleanup candidates; cancelling completed/failed jobs returns the documented conflict.

### Epic E3 — Templates and branding

#### Story 3.1 — Implement safe shared upstream access

As a integration operator, I want one enforced outbound policy, so that forms and queries cannot bypass tenant or network restrictions.

**Dependencies / gates:** 2.1, 1.3; G1.  
**Traceability:** FR-3/14; AD-16; NFR-1/4; AC-15.

**Acceptance criteria**

1. Given a registered origin/model/form, when an outbound request executes, then scheme/host/port/method/path and actual dial address satisfy allowlists; DNS changes cannot bypass checks and only trusted x-account is applied.
2. Given redirects, traversal, loopback/link-local/metadata endpoints or changed port/scheme/path, when encountered, then the request fails safely without forwarding headers; MVP follows no redirects.
3. Given large/deep or compressed responses, when limits are crossed, then wire bytes, decoded bytes, depth and time limits abort processing inside isolation and errors exclude bodies/credentials.

#### Story 3.2 — Import and manage immutable form revisions

As a template administrator, I want validated local revisions of API layouts, so that accepted jobs remain stable when upstream forms change.

**Dependencies / gates:** 3.1, 1.3; G2.  
**Traceability:** FR-1/7; AD-6/13; AC-06; PA-01.

**Acceptance criteria**

1. Given a configured name, when imported, then GET /forms/{name} retrieves its agreed JSON representation, validates it and creates a hashed draft; no upstream POST/PUT/DELETE is called.
2. Given validation/publication/edit/archive operations, when concurrent revisions change, then stale updates conflict, publication pins dependencies and archival blocks new jobs while preserving accepted jobs.
3. Given a missing published revision or changed upstream version string, when rendering/refreshing, then missing revisions fail explicitly and refresh creates a new draft; no implicit publication or mutation of an accepted snapshot occurs.

#### Story 3.3 — Compile customer-list and band layouts

As a template author, I want a shared normalized report plan, so that layout forms and operational documents render consistently.

**Dependencies / gates:** 3.2, 1.3; G2.  
**Traceability:** FR-1/8; AD-7; PA-08; NFR-7.

**Acceptance criteria**

1. Given sample_form_layout.json, when compiled under the ratified profile, then First Name/Last Name/Email/Type/Status appear in order, City and undeclared customerId do not; search/sortable UI metadata neither filters nor reorders data.
2. Given tree or band input, when normalized, then both produce versioned ReportPlan with typed expressions, source aliases, nodes and projections; mixed/unknown shapes and unsupported renderable constructs fail explicitly.
3. Given a list model/dataSource mismatch or unsupported plan version, when validated, then publication fails with a safe error; profile spacing/status/title behavior is fixture-tested rather than guessed.

#### Story 3.4 — Register and pin tenant branding

As a template administrator, I want safe tenant-owned images and styles, so that reports carry consistent branding.

**Dependencies / gates:** 3.2, 3.3; G4 language profile.  
**Traceability:** FR-8/15; AD-13/14/16; AC-06/16; PA-04.

**Acceptance criteria**

1. Given registered PNG/JPEG and named styles, when a definition is published, then content hashes are pinned and another tenant’s assets cannot be selected.
2. Given oversized/decompression-bomb images, unsupported uploads or missing assets/fonts, when validated, then bounded processing rejects them; embedded remote URLs never trigger arbitrary fetches.
3. Given later asset changes/deletion, when an accepted job executes, then its pinned dependency remains available under the retention contract; uploaded font support is not exposed.

### Epic E4 — Reliable API acquisition

#### Story 4.1 — Validate values and parameters losslessly

As a report author, I want one exact value contract, so that data survives acquisition, preview, recovery and exports unchanged.

**Dependencies / gates:** 1.3, 1.2; G4.  
**Traceability:** FR-9; AD-10; AC-02/03; NFR-2/3.

**Acceptance criteria**

1. Given omitted/defaulted/null/unknown/mistyped/out-of-range parameters, when validated before acceptance, then the approved profile yields the expected value or rejection without implicit coercion.
2. Given integer/decimal/date/datetime/null fixtures, when Value/v1 is encoded and restored, then tags, decimal coefficient/scale, field absence and array order survive exactly; dates are interpreted only by declared contracts.
3. Given decimal ties, 0.1 + 0.2, overflow, division by zero and empty aggregates, when evaluated, then approved expected values/errors hold and business rounding stage is explicit.

#### Story 4.2 — Parse the query API and enforce completeness

As a report author, I want validated model rows from the chosen API, so that malformed or incomplete responses cannot look successful.

**Dependencies / gates:** 3.1, 4.1, 1.3; G3.  
**Traceability:** FR-3/10; AD-8/9; AC-05; PA-07.

**Acceptance criteria**

1. Given a registered SourceDefinition, when fetched, then POST /api/{name}/query uses the approved QueryRequest binding and x-account; only configured pageSize/pageNum are sent and no next page/link is fetched.
2. Given query_response_schema.json envelope rules, when decoded, then result.items and all five metadata fields are required with their documented types; row order/nulls/exact numbers survive and metadata is never rendered as rows.
3. Given empty, malformed, model-incompatible or known-incomplete results, when validated, then empty arrays remain distinguishable from errors, appropriate failures occur and unknown completeness profiles cannot register. Tests with 0, 1 and more than 100 valid rows prove no fixed 100-row assumption or universal AccountID/ColumnName contract.

#### Story 4.3 — Acquire dependent sources deterministically

As a report author, I want multiple coordinated source results, so that reports combine data without races or partial publication.

**Dependencies / gates:** 4.2, 3.3.  
**Traceability:** FR-3/10; AD-9; AC-04/05; NFR-2/3.

**Acceptance criteria**

1. Given at least three REST sources with one dependency, when acquired, then independents run within bounded concurrency and dependents start only after validated prerequisite success.
2. Given cycles or overlapping targets, when definitions validate, then they fail; reversed completion timing produces identical declaration-ordered results and required-source failure cancels siblings with no partial successful report.
3. Given committed source slots and a recovered attempt, when resumed, then private typed snapshots are reused without mixing newly fetched rows into committed slots; cross-source snapshot consistency is claimed only with upstream evidence.

#### Story 4.4 — Retry transient source failures within durable budgets

As a internal application, I want bounded retries for temporary failures, so that recoverable outages do not require duplicate requests.

**Dependencies / gates:** 4.3, 2.4, 2.5; G3/G4.  
**Traceability:** FR-15; AD-5/9; PA-04; AC-16.

**Acceptance criteria**

1. Given replay-attested queries and approved transient errors, when retried, then attempt count/backoff/Retry-After stay inside the original deadline; non-replay-safe sources cannot be registered under the proposed MVP policy.
2. Given permanent mapping/authentication/validation errors, cancellation or exhausted budgets, when encountered, then no further source retry starts and a definite safe outcome is recorded.
3. Given a worker restart, when execution resumes, then cumulative source calls/bytes/time and attempt counters persist; source-call retries remain distinct from job recovery attempts.

### Epic E5 — Correct report content and exports

#### Story 5.1 — Evaluate expressions, visibility and groups

As a report author, I want bounded shared evaluation, so that totals and row selection agree across formats.

**Dependencies / gates:** 4.1, 4.3, 3.3; G4.  
**Traceability:** FR-8/9; AD-10/11; AC-02/07.

**Acceptance criteria**

1. Given supported expressions, when evaluated, then no arbitrary code, clock, file or network access is available and AST/operation/collection budgets stop excessive work.
2. Given nested/page-spanning groups, equal keys, filtered and hidden rows, when evaluated, then stable ordering and approved aggregate scopes remain independent of page breaks and visibility.
3. Given null/missing/empty datasets, when evaluated, then approved policies apply and one EvaluatedReport supplies PDF and typed tabular projections with matching business values.

#### Story 5.2 — Render bounded multipage PDF tables and bands

As a internal report recipient, I want readable complete PDFs, so that long reports preserve every row and page context.

**Dependencies / gates:** 5.1, 1.4, 3.4; G5.  
**Traceability:** FR-2/8; AD-11; AC-07/08; PA-08.

**Acceptance criteria**

1. Given one-page and multipage customer-list fixtures, when rendered, then visible columns, row order and all rows are present exactly once, repeated table headers appear and no content overlaps.
2. Given document/page/group/detail/summary bands, flow, bounded overlays and page numbering, when laid out, then declared placement and total-page passes converge under configured bounds.
3. Given zero body height, impossible keep/split rules, oversized content or missing glyphs, when rendered, then explicit bounded failure replaces infinite blank pages, lost rows or silent character substitution.

#### Story 5.3 — Support safe rich report elements

As a template author, I want the retained element set, so that operational documents need no custom renderer code.

**Dependencies / gates:** 5.2; G5.  
**Traceability:** FR-8; NFR-1/4; spec §23.

**Acceptance criteria**

1. Given text, formatted fields, PNG/JPEG, lines, rectangles, spacers and explicit page breaks, when rendered, then approved visual fixtures preserve geometry and clipping rules.
2. Given allowed and malicious HTML, when normalized, then only the approved inert internal nodes render; scripts, event handlers and remote resource fetches are rejected or stripped according to the documented sanitizer contract.
3. Given barcode and QR fixtures at supported sizes, when exported to PDF, then an independent decoder reads expected payloads; oversized payloads and unsupported symbologies fail explicitly.

#### Story 5.4 — Deliver Sales Order confirmation PDFs

As a sales application, I want an order confirmation from layout and API data, so that customers receive correct order details and totals.

**Dependencies / gates:** 5.2, 5.3, 4.4; G2/G3/G4.  
**Traceability:** FR-1/2/3/8/9; AC-02/07/08; SM-1.

**Acceptance criteria**

1. Given approved one-page and multipage Sales Order fixtures, when submitted through the pipeline, then customer name/address/contact, order date, every line and bottom total match expected data.
2. Given line-table continuation pages, when PDF output is inspected, then headers repeat, each line occurs once and customer/order summary bands follow the approved layout.
3. Given a template-only change or a required-source failure, when rerun as a new job, then the change needs no custom Go code and failure never produces a downloadable partial confirmation.

#### Story 5.5 — Export precise XLSX projections

As a internal application, I want typed Excel output from the shared plan, so that users can analyze the same business values.

**Dependencies / gates:** 5.1, 1.4; G4/G5.  
**Traceability:** FR-4; AD-11; AC-02/09; NFR-2.

**Acceptance criteria**

1. Given explicit per-collection sheets, when exported, then declared columns/types/totals and empty-data behavior match fixtures; missing/ambiguous projections and implicit joins fail.
2. Given decimals outside exact spreadsheet numeric representation, when exported, then the approved text fallback preserves values or numeric-only columns fail; no silent precision loss occurs.
3. Given row/column/cell limits, formulas or external references, when encountered, then no truncation or automatic splitting occurs and unsafe formulas/references fail; re-opened workbooks verify cell types and values.

#### Story 5.6 — Export safe CSV projections

As a internal application, I want portable CSV from the same report definition, so that tabular consumers receive complete records.

**Dependencies / gates:** 5.1, 1.4; G4/G5.  
**Traceability:** FR-4; AD-11; AC-02/09; NFR-1/2.

**Acceptance criteria**

1. Given a selected explicit collection, when exported, then headers/order/exact decimal values and empty-data behavior match the common projection; ambiguous multi-collection input fails.
2. Given separators, quotes, embedded newlines, Unicode and formula-prefix text, when written and parsed back, then CSV quoting and documented spreadsheet-injection protection preserve intended numeric meaning.
3. Given the same multi-format definition, when PDF/XLSX/CSV fixtures run, then record counts and business totals reconcile; format/output limits fail without returning a truncated successful file.

### Epic E6 — Safe local delivery and recovery

#### Story 6.1 — Publish local files through fenced upload intents

As a internal application, I want durable complete local output, so that only a verified winning attempt is downloadable.

**Dependencies / gates:** 2.4, 2.5, 5.2; G1 custody.  
**Traceability:** FR-5/12; AD-12; AC-11; PA-03.

**Acceptance criteria**

1. Given a configured persistent root, when an attempt writes, then an intent precedes file creation, opaque keys remain inside the root, symlink/traversal escapes fail and unique temp files are flushed/renamed/verified.
2. Given a valid current lease and ready file, when publication commits, then one verified output pointer and published intent transition atomically under job-then-intent locks; stale/cancelled writers cannot publish.
3. Given disk-full, permission, flush or missing-file failure, when encountered, then completion is not reported and no temporary or uncommitted file is served; no fallback to ephemeral storage occurs.

#### Story 6.2 — Recover attempts and reconcile orphan files

As a operations engineer, I want bounded crash recovery, so that worker failures do not lose track of files or publish twice.

**Dependencies / gates:** 6.1, 4.4.  
**Traceability:** FR-12; AD-4/12; AC-11/12; PA-03.

**Acceptance criteria**

1. Given forced termination during writing, after rename and before DB completion, when recovered, then fenced reconciliation adopts a verified intent or deletes/retries within the remaining budget; at most one output publishes.
2. Given competing recovery and cleanup, when ready/adopting/delete_claimed states race, then adoption is claimed before verification, adopting/published files are not orphan-swept and delete-claimed files cannot publish.
3. Given interrupted adoption/deletion or files without intents, when restarted, then claims are reconciled idempotently and untracked files require absence-of-intent proof plus grace before cleanup; stale cancellations terminate.

#### Story 6.3 — Authorize downloads and enforce expiry

As a internal application, I want controlled access for the retention period, so that report availability is predictable and tenant-safe.

**Dependencies / gates:** 6.1, 2.1; G1/G4.  
**Traceability:** FR-5/13/14; AD-13; AC-01/14; PA-03.

**Acceptance criteria**

1. Given authorized and unauthorized output requests, when fetched, then tenant/caller rules and integrity checks apply, raw filesystem paths are not exposed under the proposed custody model and partial files remain inaccessible.
2. Given the default or overridden pinned retention, when logical expiry passes with deletion paused, then new downloads are denied and active streams stop under the approved policy; completed execution remains completed.
3. Given cleanup/restart and changed tenant settings, when run, then only eligible outputs are removed, new settings do not rewrite pinned jobs and metadata/source snapshots/idempotency tombstones follow distinct policies; copied consumer files are not claimed revocable.

### Epic E7 — Preview and consumer experience

#### Story 7.1 — Preview private drafts using sample data

As a template author, I want a safe draft preview, so that layout changes can be checked before publication.

**Dependencies / gates:** 3.3, 3.4, 4.1, 5.2, 6.1; G2/G4.  
**Traceability:** FR-15; AD-14; PA-04; AC-13/16.

**Acceptance criteria**

1. Given a caller-owned draft and required sample sets, when a PreviewDefinition is created, then isolated validation uses the same item contracts/Value codec and returns an immutable content-hashed previewKey.
2. Given a preview submission, when executed, then the normal compiler/render/storage/authorization/limits apply without live source calls or publication; source completeness checks are not falsely applied to declared sample fixtures.
3. Given changed samples or definition expiry, when jobs/replays use previewKey, then changes require a new immutable key, accepted jobs retain their pinned inputs and another caller cannot access them.

#### Story 7.2 — Support synchronous waits over durable jobs

As a internal application, I want a short synchronous response when possible, so that small reports complete conveniently without a second execution path.

**Dependencies / gates:** 2.3, 2.4, 6.3.  
**Traceability:** FR-11; AD-14; AC-10.

**Acceptance criteria**

1. Given a sync render request that finishes inside the wait window, when responding, then 200 identifies the same durable job and authorized output routes.
2. Given wait timeout or client disconnect, when work continues, then timeout returns 202 with the original job and disconnect neither cancels nor duplicates execution.
3. Given a global deadline/resource overrun, when processing fails, then the job fails rather than extending its budget to satisfy a sync wait; queue and HTTP use identical validation/idempotency.

#### Story 7.3 — Publish capability and compatibility contracts

As a consuming application developer, I want accurate supported-feature and version information, so that integrations fail clearly instead of silently degrading.

**Dependencies / gates:** 2.2, 3.3, 7.1, 7.2, 5.5, 5.6.  
**Traceability:** FR-15; NFR-7; AD-14; AC-17; PA-02/05.

**Acceptance criteria**

1. Given the MVP manifest, when compared with endpoint/schema behavior, then preview, branding, cancellation, retries and idempotency are enabled and unsupported callbacks/pagination/connectors fail without false acknowledgement.
2. Given supported old and unsupported new request/template/plan versions, when submitted, then documented semantics remain stable or safe actionable incompatibility errors are returned; migration guidance accompanies breaking changes.
3. Given a consumer integration example, when run, then it demonstrates queue receipt, accepted/rejected state, polling and authorized retrieval under the approved contract without callbacks.

### Epic E8 — Operational readiness

#### Story 8.1 — Isolate resource use and enforce tenant fairness

As a operations engineer, I want bounded jobs and admission control, so that one report cannot interrupt another tenant.

**Dependencies / gates:** 2.4, 4.3, 5.2, 6.1.  
**Traceability:** NFR-1/4/5; AD-15; AC-16.

**Acceptance criteria**

1. Given acquisition through rendering, import and preview validation, when run, then heavy decoding/evaluation stays inside limited subprocesses; the coordinator handles bounded references rather than buffering rows/bodies.
2. Given tiny expanding inputs, extreme expressions/images/pages or time/byte/memory limits, when exceeded, then the isolated job fails and another tenant’s concurrent valid job continues.
3. Given saturated and recovering queues, when admitted, then per-tenant concurrency and memory reservations enforce fairness, retries retain original budgets and unavailable storage stops new admissions.

#### Story 8.2 — Expose private operational diagnostics

As a operations engineer, I want safe metrics and audit events, so that failures can be diagnosed without exposing report data.

**Dependencies / gates:** 2.4, 6.2, 8.1.  
**Traceability:** NFR-6; AD-13/15.

**Acceptance criteria**

1. Given normal and failed jobs, when telemetry is recorded, then tenant/requester, versions, correlation, phases/timings, safe outcomes and resource usage are available without raw rows, source bodies, secrets or internal destinations.
2. Given load/failure fixtures, when dashboards or metric assertions run, then queue age, distinct outcomes, source/render failure, throttling, disk/cleanup/orphan indicators and fairness are visible.
3. Given configured audit and private-snapshot retention, when expiry cleanup runs, then records/files are removed according to separate policies and diagnostics retain only approved metadata; tracing is not required implicitly.

#### Story 8.3 — Validate deployment, migration and recovery

As a operations owner, I want a tested operational envelope, so that the proposed topology has explicit recovery limits.

**Dependencies / gates:** 6.2, 6.3, 8.1, 8.2; G6.  
**Traceability:** NFR-5/7; AD-15; PA-03/05.

**Acceptance criteria**

1. Given the single execution/storage-host proposal and the source horizontal-scaling requirement, when topology is decided, then owners explicitly accept a scoped limitation or revise storage/routing before rollout; multi-host execution/HA is not claimed from control replicas alone.
2. Given a persistent production-like volume and database, when process/volume/host failures and restore drills run, then intent/file reconciliation, download routing, graceful drain and measured recovery/data-loss outcomes are recorded.
3. Given schema/worker upgrades, when migrations and compatibility checks run, then supported jobs remain valid, unsupported versions fail safely and documented recovery procedures do not silently reinterpret data.

#### Story 8.4 — Run release acceptance and workload qualification

As a product and operations owner, I want traceable scenario and workload evidence, so that release decisions use observed outcomes.

**Dependencies / gates:** 5.3, 5.4, 5.5, 5.6, 6.2, 6.3, 7.1, 7.2, 7.3, 8.1, 8.2, 8.3; G1–G6.  
**Traceability:** FR-1–FR-15; NFR-1–NFR-7; AC-01–AC-17; PA-01–PA-08; SM-1–SM-5.

**Acceptance criteria**

1. Given the coverage map below, when qualification runs, then every retained AC/PA has a passing result or an explicit unresolved blocker; invoice, purchase order and pick-list fixtures work without custom Go unless scope was explicitly revised.
2. Given pinned complete inputs, when repeated/cross-worker fixtures run, then PDF/XLSX/CSV content and approved byte-determinism expectations are checked; library/font changes require compatibility evidence.
3. Given agreed hardware, data, source behavior, concurrency, queue depth and cold/warm windows, when load tests run, then end-to-end and render-only percentiles, failures, exclusions, resource growth and fairness are reported. Draft latency/reliability numbers remain unproven until owners adopt criteria and results support them.

## Requirement coverage

Primary implementation owners are listed here; Story 8.4 assembles release evidence rather than substituting for story-level tests.

| Requirement | Coverage |
| --- | --- |
| FR-1 JSON layout retrieval | 1.3, 3.1, 3.2, 3.3 |
| FR-2 Sales Order PDF | 5.2, 5.4 |
| FR-3 multiple sources / extension boundary | 1.1, 3.1, 4.2, 4.3 |
| FR-4 PDF/XLSX/CSV | 1.4, 5.2, 5.5, 5.6 |
| FR-5 local output | 6.1, 6.2, 6.3 |
| FR-6 queue submission | 2.1, 2.2, 2.3, 7.3 |
| FR-7 template lifecycle | 3.2, 3.4 |
| FR-8 layout/elements | 3.3, 3.4, 5.1, 5.2, 5.3 |
| FR-9 parameters/expressions | 4.1, 5.1 |
| FR-10 query/completeness | 1.3, 4.2, 4.3 |
| FR-11 sync/async | 2.2, 7.2 |
| FR-12 job recovery | 2.4, 6.1, 6.2 |
| FR-13 retention/access | 1.2, 6.3, 8.2 |
| FR-14 tenant/caller authorization | 2.1, 3.1, 6.3 |
| FR-15 MVP capabilities | 2.3, 2.5, 3.4, 4.4, 7.1, 7.3 |
| NFR-1 isolation/security | 2.1, 3.1, 3.4, 5.3, 5.5, 5.6, 6.3, 8.1 |
| NFR-2 correctness | 4.1–4.3, 5.1–5.6 |
| NFR-3 reproducibility | 1.4, 3.2, 3.4, 4.1, 4.3, 8.4 |
| NFR-4 containment | 3.1, 3.4, 4.4, 5.1, 5.2, 8.1 |
| NFR-5 reliability/fairness/scaling | 2.4, 6.2, 8.1, 8.3; scaling discrepancy requires G6 |
| NFR-6 operability/privacy | 2.4, 8.2 |
| NFR-7 compatibility | 1.1, 1.3, 3.3, 7.3, 8.3 |

## Acceptance traceability and scope interpretation

The IDs remain those of the source documents. This table explicitly records interpretations needed after the user's later scope decisions; it does not silently rewrite the spec.

| Acceptance | Primary stories | Required interpretation / evidence |
| --- | --- | --- |
| AC-01 identity/isolation | 2.1, 6.3 | Approved role matrix; forged identities and cross-tenant/caller negatives |
| AC-02 exact values | 4.1, 5.1, 5.4–5.6 | G4 expected results across formats, including business rounding stage |
| AC-03 parameters | 4.1, 2.2 | Fail invalid parameters before accepted job creation |
| AC-04 source ordering/failure | 4.3 | Overlap rejection, reordered completions, sibling cancellation |
| AC-05 complete/empty acquisition | 4.2, 5.1, 5.5, 5.6 | Single-response completeness only; no automatic page traversal. Continuation/incompleteness evidence follows approved source profile; empty exports follow G4 |
| AC-06 immutable/reproducible | 1.4, 3.2, 3.4, 4.3, 8.4 | Pinned dependencies and byte-comparison gate; fragment implementation remains unselected |
| AC-07 groups | 5.1, 5.2 | Nested scopes, hidden/filtered rows, page spanning, stable ordering |
| AC-08 bounded pagination | 5.2, 5.4 | PDF page layout, not upstream API pagination |
| AC-09 spreadsheet projection | 5.5, 5.6 | Exact values, limits, explicit sheets and injection safety |
| AC-10 sync continuation | 7.2 | Same job after timeout/disconnect; global budgets remain effective |
| AC-11 recovery/duplicates | 2.4, 6.1, 6.2 | Local write/rename/publication crash points replace object-store multipart cases; future adapters retain conformance obligation |
| AC-12 cancellation | 2.5, 6.2 | Required MVP capability, including publication race and stale cancellation |
| AC-13 client idempotency | 2.3, 7.1 | Required MVP capability; scope/windows await G4 |
| AC-14 expiry | 6.3 | Logical expiry versus deletion lag; active streams subject to ratified custody policy |
| AC-15 outbound security | 3.1 | MVP rejects all redirects; permitted-redirect traversal applies only to a future explicitly enabled policy |
| AC-16 resource isolation | 3.4, 4.4, 8.1 | Entire acquisition-to-render pipeline and preview/import validation isolated |
| AC-17 capability manifest | 7.3 | Manifest matches enabled behavior; callbacks and API pagination unsupported |
| PA-01 external layout/lifecycle | 1.3, 3.2 | Real GET transport evidence; no upstream mutations |
| PA-02 queue contract | 2.2, 2.3, 7.3 | Durable acceptance/rejection and result discovery |
| PA-03 local storage | 6.1–6.3, 8.3 | Root containment, integrity, expiry and failure/recovery |
| PA-04 selected capabilities | 2.3, 2.5, 3.4, 4.4, 7.1 | Preview/branding/cancel/retry/idempotency; callbacks deferred |
| PA-05 compatibility | 1.3, 7.3, 8.3 | Versioned schemas and migration behavior |
| PA-06 workloads | 8.4 | Agreed environment, methodology and complete results |
| PA-07 query response | 1.3, 4.2, 4.3 | Required envelope, model contracts, no 100-row assumption or auto paging |
| PA-08 customer list | 3.3, 5.2 | Five visible columns, hidden City, no implicit filter/sort or customerId column |
| Spec §23 additional scenarios | 4.3, 5.3, 5.6, 8.4 | Three sources with dependency; one definition in three formats; scanner and inert HTML; invoice/PO/Sales Order/pick list without custom Go |

### Additional acceptance coverage introduced by the architecture

These planning identifiers supplement AC/PA coverage; they do not add new user-approved product scope.

| ID | Scenario | Stories |
| --- | --- | --- |
| IA-01 | Canonical Value round trip and decimal preservation through recovery/preview | 1.3, 4.1, 4.3, 7.1 |
| IA-02 | Atomic receipt aliases and idempotency across HTTP and queue | 2.2, 2.3 |
| IA-03 | Cleanup versus adoption/publication race and interrupted delete claim | 6.1, 6.2 |
| IA-04 | DNS actual-dial validation, redirects denied, shared forms/query egress policy | 3.1 |
| IA-05 | Sample preview has no live data acquisition; immutable samples survive accepted jobs | 7.1 |
| IA-06 | Acquisition/decoding and draft imports obey process resource limits | 3.1, 8.1 |
| IA-07 | Single-host volume outage, owning-host download routing and restored metadata/file consistency | 8.3 |
| IA-08 | No sensitive source snapshots or report bodies leak through telemetry; distinct cleanup policies | 8.2 |

## Delivery slices and completion rule

1. **Contract/evidence foundation:** 1.1–1.4. G1/G4 decisions and G2/G3 integration evidence can progress alongside isolated bootstrap and fixtures. Do not hold unrelated work for an unanswered policy question.
2. **First end-to-end customer-list PDF:** 2.1–2.5, 3.1–3.4, 4.1–4.4, 5.1–5.2, 6.1–6.3, with the isolation controls in 8.1. Exercise acceptance, query, rendering, publication and download against approved test integrations.
3. **Complete report feature set:** 5.3–5.6 and 7.1–7.3 add rich elements, Sales Order, XLSX/CSV, preview and synchronous consumer behavior; this does not make selected MVP features optional.
4. **Release qualification:** 8.2–8.4 plus consolidated gate evidence. Operations work can start earlier; only production sign-off waits for all retained scope and gate closure.

A story is done only when its criteria have executable evidence, relevant security/failure cases pass, contracts/docs are updated, and its required decisions are recorded. A gate-dependent prototype is not a completed production integration. Release requires AC/PA/IA coverage results, resolution of blocking discrepancies and agreed workload evidence. No performance or durability claim follows from this planning document alone.

## Open decisions and reconciliation

- **Scope:** confirm the retained source must-haves and optional features; do not drop invoice/PO/pick-list or rich elements for convenience. Story 8.4 retains them pending an explicit scope change.
- **Submission and identity:** PostgreSQL inbox/direct enqueue, polling, tenant/caller provisioning and proposed role matrix need G1. The simple queue requirement does not itself select a provider.
- **Template/data contracts:** confirm form transport, local lifecycle, version ownership, tree-to-band semantics and real Sales Order fixtures through G2; source completeness, filters and replay safety through G3. The query schema establishes types, not count meaning or unlimited results.
- **Values/policies:** G4 owns numeric/null/rounding/grouping/empty/language behavior, retention custody and retry/key windows. Draft defaults are not user approval.
- **Libraries and determinism:** G5 must select and prove dependencies. Byte-identical exports remain an evidence gate, not a proven property.
- **Scaling conflict:** the PRD retains horizontal scaling while the architecture proposes one execution/storage host. G6 must explicitly reconcile this before deployment; optional control replicas do not satisfy multi-host workers.
- **Metrics and ownership:** name application/product/source/operations owners and approve representative workloads, SLOs, recovery objectives, quotas and retention settings. Draft p95 values and reliability percentages have no benchmark evidence yet.
- **Source-spec drift:** local files, selected MVP capabilities, deferred callbacks/API pagination, chosen API routes and the form-tree sample supersede parts of the older spec. AC-11 object-store language and AC-15 permitted redirects need contextual interpretation as above. No source document is edited by this backlog.

**Next implementable action:** bootstrap Story 1.1 and prepare the decision/fixture artifacts in 1.2–1.3. Keep implementation against test fixtures until the specific real-integration gates close. This backlog is complete as a planning draft; it is not a claim that product decisions or architecture assumptions have been ratified.
