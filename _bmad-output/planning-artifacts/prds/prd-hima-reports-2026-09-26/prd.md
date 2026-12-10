---
title: Multi-Tenant Reporting Engine
status: draft
created: 2026-09-26
updated: 2026-10-21
---

# PRD: Multi-Tenant Reporting Engine

## 1. Purpose and decision status

A shared reporting service for the owner's internal applications, producing operational documents from JSON templates and API data. This Fast-path draft supplies a product contract for review and architecture planning. It is not finalized: scope and policy questions below require decisions, and performance has not been measured.

Sources: [current spec](../../../../.specs/SPEC.md), [historical review](../../../reviews/spec-review-2026-09-23.md), [finding dispositions](../../../forge/reporting-spec-gaps/gap-coverage.md), and [forge rationale](../../../forge/reporting-spec-gaps/forge-report.html). The review's 36 observations have draft dispositions; they are not 36 outstanding defects or evidence of approval. The source spec remains unchanged. The data API reference is [api_swagger.json](../../../../.specs/api_swagger.json), operation `QueryModelData`: `POST /api/{name}/query`. Use [query_response_schema.json](../../../../.specs/query_response_schema.json) as the response-parsing reference, overriding Swagger’s `Void` placeholder. [sample_form_layout.json](../../../../.specs/sample_form_layout.json) is the user-supplied concrete layout example for a simple customer list report.

Decision labels apply throughout:
- **Confirmed:** spec §2 or explicit subsequent user direction. Later user direction supersedes conflicting source assumptions.
- **Source requirement:** carried from the current spec outside its confirmed-decision list; included in this working draft, not independently approved by this PRD exercise.
- **[ASSUMPTION A-N]:** a proposed policy needing validation; normative wording in the earlier draft does not establish user approval.
- **Optional:** inclusion has not been selected. Conditional acceptance applies only if included.

## 2. Vision, audience, and scenario

Enable internal applications to request consistent reports without writing custom rendering code for every document. Keep the underlying sales, purchasing, warehouse, approval, and accounting workflows in their owning applications. Template changes should express document presentation independently of those workflows.

**Confirmed audience:** the owner's internal consuming applications. External customer applications are outside the first-release audience. Multi-tenant separation remains required. Specific applications, operators, recipients, tenant definition, adoption baseline, and business owner are not yet named.

**Jobs to be done:** request a report using business identifiers and an approved layout; obtain the required output format; determine whether generation succeeded or failed; change layouts without modifying the engine; operate generation without exposing another tenant's data. Administrative and operational actors are capability roles inferred from the spec, not researched personas.

**UJ-1 — Sales Order confirmation (user-supplied scenario).** An internal application requests a Sales Order confirmation through a queue. The engine fetches the JSON layout using GET /forms/{name} and business data using POST /api/{name}/query, with the required x-account header on both requests. The report header shows customer name, address, contact details, and order date. A table lists order lines, followed by a total. On page continuation, table column headers repeat. The generated document is PDF. How the application receives completion and how a human uses the file remain open; no email or print workflow is inferred.

**UJ-2 — Customer list (user-supplied layout example).** Use form `customers-list`, version `1.0.0`, titled Customers, in list mode. Its primary model alias and model name are `customers`; the model reference and list dataSource both specify version `1.0.0`. The template is a column-direction flex container holding a list whose default display mode is table. Declared columns, in order, are First Name, Last Name, Email, Type, Status and City; City is explicitly hidden. `customerId` is the primary key, not a declared output column. This example complements rather than replaces the Sales Order scenario.

[ASSUMPTION A-13] For static list exports, render the five visible columns in declaration order and omit City; preserve returned row order unless an explicit query ordering is provided. Search/sort controls and compactList availability are UI metadata, not a request to implement interactive PDF/Excel/CSV controls. `sortable: true` does not specify a sort direction. Mapping named spacing (`md`), status styling and default/alternate display modes needs a renderer profile. This interpretation is proposed; the sample is not a complete template schema.

**Confirmed constraints:** Go; API-managed JSON templates; band-based flow layout with bounded absolute placement; sanitized HTML; multiple REST/JSON sources including dependencies; private-network upstream APIs with authentication `none` for MVP; PDF/XLSX/CSV; configurable retention with a 24-hour default; sync and async support; built-in fonts. User clarification expands storage beyond object storage and makes queue-based application requests the primary scenario.

## 3. Glossary

- **Tenant:** isolation boundary for templates, sources, executions, assets, settings and outputs; its mapping to internal business units/applications is undecided.
- **Consuming application:** internal software requesting a report.
- **Template:** JSON layout, parameter, source and format definition; a published version identifies an immutable definition.
- **Source:** a registered provider of report data; REST/JSON initially, with future database extensibility.
- **Job:** durable tracked report execution, distinct from individual worker attempts.
- **Output:** generated PDF, XLSX or CSV file, with a storage destination and availability lifecycle.
- **Storage destination:** configured local-file location in MVP; SFTP and online storage are future extension targets.
- **Report header/footer:** document-level bands; equivalent to the spec's documentHeader/documentFooter, distinct from page header/footer.

## 4. Functional requirements

FR-1–FR-6 retain their previously assigned meanings. Acceptance references AC-01–AC-17 point to spec §23.1; they preserve provenance, not blanket approval of associated proposed policies.

### 4.1 Templates and report content

**FR-1 — JSON-defined reports [Confirmed].** Fetch the report layout using `GET /forms/{name}` (`GetForm`) with the required `x-account` header; fetch report data separately through `POST /api/{name}/query`. Resolve the form name and tenant account through authorized configuration. Layout specifies document/page headers and footers, detail bands and record collections. Validate the decoded JSON layout before rendering. The supplied customers-list example establishes a concrete layout object: name/version/title/description/mode/models/fields plus a template tree of tag/id/props/children nodes. Its flex/list structure must be supported as a list-report input. The file shows no outer response wrapper; a universal GET transport envelope and publication/version guarantees remain unspecified. Compatibility with the spec’s bands representation remains OQ-3. Do not assume the data response’s `result.items` envelope also applies to layout retrieval.

**FR-2 — Sales Order PDF [Confirmed].** Realize UJ-1 with the customer/order fields, all order lines and a bottom total. Repeat line-table headers on continuation pages with no missing, duplicate or overlapping rows. Test a one-page and a multipage fixture with expected fields and totals. Arithmetic, grouping and pagination references: AC-02, AC-07, AC-08; unresolved arithmetic policy is A-4.

**FR-7 — Template lifecycle [Source requirement].** Create, validate, edit, publish, retrieve and archive templates. Jobs resolve an exact published version. [ASSUMPTION A-1] Publication freezes render-affecting assets/styles/fragments; stale draft updates conflict, and archival blocks new jobs but preserves accepted jobs. Acceptance: AC-06 plus publication-race and archival scenarios PA-01. Layout retrieval is confirmed as GET /forms/{name}; reconcile this external source with publication/version ownership before implementation. The fetch operation itself does not establish immutable versions or authorize the reporting engine to create, overwrite or delete upstream forms.

**FR-8 — Layout and elements [Source requirement].** Support document/page headers and footers, group headers/footers, detail and summary bands; text, formatted fields, tables, PNG/JPEG assets, barcode/QR, sanitized HTML, lines, rectangles, spacing and page breaks. Support row/column flow, bounded overlays, scoped totals, visibility, page numbering, overflow and repeated headers. Impossible pagination fails in bounded time, not through row loss or endless blank pages. Acceptance: AC-07/08 and independent barcode/QR scanning, inert HTML and no-overlap fixtures from spec §23. A-5 covers proposed grouping, empty-data and language rules.

**FR-9 — Parameters and expressions [Source requirement].** Validate parameters before accepting a job and evaluate expressions without arbitrary code, file or network access. Distinguish missing, null, invalid and out-of-range values. Preserve numeric values consistently across formats; fail unsupported arithmetic instead of silently altering totals. Acceptance: AC-02/03. [ASSUMPTION A-4] Carry the spec's strict parameter/null/aggregate and exact-decimal profile as a proposal until business examples validate it.

### 4.2 Acquisition and exports

**FR-3 — Multiple sources and future connectors [Confirmed].** Combine multiple API sources, including calls depending on earlier results. Fetch report data using `POST /api/{name}/query` from the supplied API reference; `{name}` selects the model and `x-account` is a required tenant/configuration header. Resolve the model and account through authorized source configuration, not arbitrary caller overrides. Provide an extension boundary for future PostgreSQL, MySQL and other database sources; actual database connectors are deferred. Demonstrate at least three REST sources including a dependent call. Reject invalid dependencies and unsafe destinations. Acceptance: AC-04/05/15, subject to A-3 completeness policy.

**FR-10 — Query acquisition and data completeness [Query endpoint confirmed; pagination deferred].** Fetch data using `POST /api/{name}/query` with an `application/json` QueryRequest. The reference documents nullable `props` (string array), `filter` (object), `orderBy` (string array), and integer `pageSize`/`pageNum` fields. Automatic page traversal and multi-page collection assembly are deferred by user direction on 2026-10-19, superseding their earlier MVP inclusion. Multiple independent or dependent sources remain supported. PDF pagination and repeated table headers are unaffected.

Treat each configured query response as one acquisition result; do not automatically increment page numbers or follow continuation links. Parse the root `result` object using the supplied response schema. Report records are in `result.items` (array); retain integer `count`, `currentPage` and `pageSize`, array `selectedProps`, and object `properties` as separate metadata. All six result fields and the root result are required by the supplied schema. Missing or incorrectly typed envelope fields fail source mapping; never silently turn malformed data into an empty collection. Preserve item order, field names, nulls and exact numeric values.

The schema is JSON Schema draft-04 and contains 100 positional item definitions with model-specific fields and matching property metadata. This is not a required result length or a universal Sales Order schema. Use the documented envelope for parsing and a model-appropriate record contract for row validation; do not apply those particular model fields indiscriminately to every query. Empty `items` is distinct from missing/nonarray items and follows the pending empty-report policy. Do not treat metadata as report rows or executable formatting instructions.

The response reference establishes field types, but not whether count means total matching records or returned-page count, page-number base, query defaults, or an unbounded-query mode. Do not infer completeness from these fields until their semantics are verified, and do not auto-fetch further pages. Concrete filter syntax and model-specific field mapping still need representative fixtures. The optional `templateForm=true` mode is documented but its alternative request schema is not linked by this operation; using it is not a confirmed requirement.


[ASSUMPTION A-3] All sources are required, overlapping targets are rejected, and known-incomplete/partially failed acquisition fails rather than publishing an apparently complete report. These policies remain proposed. Acceptance: AC-04/05/15 and PA-07. AC-05 retains completeness checks; it no longer implies fetching subsequent API pages. OQ-4 now concerns the selected query's response/filter/completeness contract, not selection of pagination protocols.


**FR-4 — PDF, Excel and CSV [Confirmed].** Generate all three formats; UJ-1 uses PDF. Preserve one-template/multiple-format capability from spec §23. [ASSUMPTION A-6] XLSX sheets and CSV columns use explicit projections, not inferred joins; tabular output need not reproduce PDF page decoration. Exceeding a format limit fails without truncation. Precision-sensitive numbers remain exact or fail explicitly. Template formulas, external workbook references and silent sheet splitting are proposed exclusions. Acceptance: AC-09 and the three-format fixture.

### 4.3 Submission, lifecycle and delivery

**FR-6 — Queue-based submission [Confirmed].** Internal applications request reports through a simple initial queue integration; support extension to other queue options. Queue provider is an architecture decision. The product must define acceptance, job identity, required request fields, invalid-request feedback and completion/result discovery without binding them to a provider. Direct producer publication versus API-mediated enqueueing remains OQ-2. Acceptance: AC-11 and queue contract scenarios PA-02.

**FR-11 — Sync and async execution [Confirmed modes; proposed behavior].** Retain both modes pending explicit scope revision. [ASSUMPTION A-7] Both create a durable job; exceeding sync thresholds returns the same job for async continuation, and disconnect does not cancel it. Global limits still fail the job. Acceptance: AC-10. Queue-first usage does not silently remove synchronous support.

**FR-12 — Job status and recovery [Source requirement].** Expose progress and sanitized outcomes; repeated delivery and worker failure must not produce multiple published results. Recover or terminate abandoned attempts within bounded policy, with cleanup of untracked outputs. [ASSUMPTION A-7] Execution completion and output expiry are separate; stale workers cannot replace a committed result. Acceptance: AC-11/14. Concrete state transitions, fencing and durable handoff mechanisms belong in the architecture addendum.

**FR-5 — Configurable storage [Confirmed].** Store generated outputs as local files in the first release, with a configurable output location. SFTP and online storage such as S3 are deferred; preserve an extension boundary for later backends. Preserve tenant boundaries, authorized result access, result integrity and retention for local-file output. Local-file access and custody remain OQ-7; API-only download mediation is A-8, not confirmed. Acceptance: AC-01/14 plus local-file conformance scenarios PA-03.

**FR-13 — Retention and output access [Confirmed retention; proposed access policy].** Default retention is 24 hours, configurable by tenant. Separate file retention from execution/audit retention. [ASSUMPTION A-8] Expiry denies new downloads independently of deletion lag, active streams stop at expiry, and settings changes affect new jobs. Result access must account for local/SFTP files already copied outside engine control; the engine cannot revoke copies held by consumers. Acceptance: AC-14; custody and cleanup responsibilities are OQ-7.

### 4.4 Access and capability selection

**FR-14 — Tenant and caller authorization [Source requirement].** Isolate all tenant-owned resources and ensure registered upstreams cannot return another tenant's records. Trusted identity must accompany API and queue requests; private networking alone does not establish caller permissions. [ASSUMPTION A-2] Executors access only their own jobs, while tenant report administrators may access all tenant jobs. Identity integration and role model require confirmation. Acceptance: AC-01/15.

**FR-15 — Capability selection [MVP selections confirmed].** Publish the enabled feature set and reject unsupported options explicitly (AC-17). Preview, branding, cancellation, retries and client idempotency are included in MVP; completion callbacks are deferred. Reusable fragments, tenant locale/time zones, JSON-path validation errors and distributed tracing remain unselected. Client idempotency supplements mandatory worker duplicate protection. AC-12 and AC-13 now apply to MVP; their proposed policy details still require validation.

The following acceptance details are Fast-path proposals, not additional user-approved policy:
- **Preview:** interpreting the selection as the spec's sample-data preview, render a draft against supplied sample data using the normal validation/rendering rules. Verify invalid drafts fail safely and preview does not publish or change an immutable version. Whether live-data preview is needed remains open.
- **Branding:** interpreting the selection as registered tenant assets and named styles, verify a tenant's logo/styles appear in output and another tenant's assets cannot be referenced. Uploaded fonts remain deferred; format-specific branding fidelity needs fixtures.
- **Cancellation:** test queued and active jobs, including cancellation versus completion and upload races; expose a definite outcome and prevent publication after cancellation wins (AC-12). Final race and cleanup semantics remain proposed.
- **Retries:** interpreting the selection as transient source-call retries, retry eligible failures within bounded attempts and the job deadline; do not retry permanent errors or unsafe operations. Test exhaustion, budget accounting and eventual success. Worker recovery is a separate existing requirement.
- **Client idempotency:** equivalent concurrent submissions with the same scoped key resolve to one job; changed content conflicts. Test failed/expired results and key-window expiry (AC-13). [ASSUMPTION A-9] Exact retry limits, key scope and retention windows remain proposals.

Completion discovery is still required through the agreed status/result contract even without callbacks; deferring callbacks does not select polling or another notification transport automatically. PA-04 covers these MVP features.

## 5. Nonfunctional requirements

- **NFR-1 — Isolation and security:** tenant boundaries apply to endpoints, templates, assets, jobs, caches, queue processing and every storage backend. Block SSRF, hostile HTML, unsafe images and spreadsheet formula injection. Private unauthenticated REST remains limited to a controlled network. Future DB/SFTP credentials require their own security contract (AC-01/09/15).
- **NFR-2 — Correctness:** no silent record loss, monetary precision loss, partial-result success or output overwrite. Explicitly document optional/null data and rounding. Reconcile typed output values across formats (AC-02/04/05/07/09).
- **NFR-3 — Reproducibility:** preserve the source requirement for reproducible output under identical complete inputs. [ASSUMPTION A-10] Byte-identical output with pinned manifests is the proposed verification level; live APIs do not guarantee repeated or cross-source snapshots (AC-06).
- **NFR-4 — Resource containment:** enforce configured time, source calls/bytes, expression work, rows, pages, output size, concurrency and memory limits across retries and processing stages. One job's exhaustion must not interrupt unrelated tenants (AC-16). Proposed numerical caps remain unvalidated, not promised capacity.
- **NFR-5 — Reliability and fairness:** durable acceptance, bounded recovery and at most one published result despite duplicate delivery or crash. Fairness prevents one tenant monopolizing capacity; APIs/workers must support horizontal scaling. Architecture must reconcile local-file storage with these source requirements (AC-11).
- **NFR-6 — Operability and privacy:** record tenant/requester, template/renderer versions, status, timing, format and sanitized errors. Correlate failures without logging full report/customer data, source bodies, secrets or internal destinations. Track queue wait, source/render failures, bytes/pages, throttling, cleanup lag and resource use. Distributed tracing is optional.
- **NFR-7 — Compatibility:** version the template/public integration contract; unsupported capabilities fail explicitly. [ASSUMPTION A-11] Breaking schema/request changes require an explicit version and migration guidance, not silent reinterpretation (PA-05).

## 6. MVP scope and non-goals

**Confirmed core:** internal applications, API-origin JSON layouts/data, Sales Order PDF scenario, PDF/XLSX/CSV, multi-source REST, Go, band layout, private unauthenticated upstreams, built-in fonts, configurable retention, queue extensibility and both execution modes. Local-file output storage is confirmed for the first release; SFTP and online storage are deferred extension targets.

**Source must-haves retained for discussion:** other operational document types (invoice, purchase order, pick list), immutable template management, full listed layout/element set, sandboxed expressions, quotas, stateless scalable workers, execution/audit records and tenant security. No automatic scope reduction is inferred from internal use or Fast path.

**Additional confirmed MVP features:** preview, branding, cancellation, retries and client idempotency. **Deferred:** completion callbacks.

**Optional, not selected:** reusable fragments, tenant locale/time zones, JSON-path validation errors and distributed tracing. [ASSUMPTION A-12] These remaining items are not release commitments until selected; this is not a user rejection of them.

**Confirmed/deferred boundaries:** future DB connectors; uploaded fonts; visual designer; email/direct printing; service-owned scheduling; underlying sales/accounting workflows; permanent archival; arbitrary code/browser JS; PDF encryption/signatures/PDF-A; HTML/XML export; GraphQL/SOAP/plugin sources; SVG. Automatic paginated API retrieval is deferred for now; report data comes from the selected query endpoint. This does not establish that one response contains an unlimited dataset. Partial-source exclusion and formula/sheet-splitting exclusions remain proposals A-3/A-6, not irrevocable MVP cuts.

## 7. Success metrics and acceptance

No adoption baseline, reference environment, load distribution or measured performance exists. Product owner and internal application owners must set these before release sign-off. Performance numbers below are source draft targets, not observations or validated commitments.

- **SM-1 — Scenario correctness:** all agreed Sales Order single/multipage fixtures pass field, row, total and repeated-header checks (FR-1/2/8/9). Extend to the other source document types without custom Go code.
- **SM-2 — Safe outcomes:** zero cross-tenant disclosures, silently truncated/partial successful reports or duplicate published results in the agreed acceptance suite (FR-3/5/10/12/14). This test target does not claim production risk is zero.
- **SM-3 — Proposed latency:** 100-line PDF p95 under 3s and 1,000-line PDF p95 under 10s excluding source latency; 100,000-row CSV under 30s and XLSX under 90s; submission p95 under 300ms; queue start p95 under 10s at undefined normal load. Validate FR-4/6/11 on agreed data and hardware; measure end-to-end latency alongside renderer-only time.
- **SM-4 — Proposed reliability:** source target 99.5% successful jobs excluding source-data failures. Before adopting it, define evaluation window, terminal outcomes, denominator, treatment of retries/cancellations and reporting of excluded failures. Count distinct jobs, not attempts (FR-12).
- **SM-5 — Internal value [open]:** application owners supply current time/effort for creating and changing reports, then set an improvement/adoption target. Do not invent ROI or user counts.
- **Counter-metrics:** SM-3 must not improve by omitting rows, lowering output fidelity or excluding queue time from all dashboards. SM-4 must show source failures separately and cannot improve by rejecting valid work; track acceptance/rejection rate, queue age, per-tenant fairness and operator recovery effort. Track memory/output growth alongside speed.

Source acceptance AC-01–AC-17 is referenced inline in FRs/NFRs. AC-12/13 now apply to the confirmed MVP cancellation and client-idempotency capabilities; exact policy defaults remain subject to confirmation. Also retain spec §23's three-source/dependency, three-format, scanner, HTML and document-type acceptance. Proposed additions:
- **PA-01:** retrieve the configured form using GET /forms/{name} and the trusted x-account header; parse and validate its agreed JSON representation before rendering. Test failed retrieval, malformed or unsupported layouts, and unauthorized account/form selection. Do not apply the query data envelope to forms or invoke upstream mutation endpoints during retrieval. Use sample_form_layout.json as the concrete flex/list layout fixture (PA-08). Once lifecycle ownership is resolved, verify concurrent changes and retries use the intended immutable layout; a version string alone is not proof of immutability.
- **PA-02:** queue contract tests valid, malformed, unauthorized and duplicate requests; consuming application discovers acceptance, failure and final result through the agreed boundary.
- **PA-03:** local-file output passes configured-location, tenant isolation, integrity, write-failure/recovery and expiry/cleanup tests under its declared ownership/access model. Future backends must satisfy equivalent conformance criteria before enablement.
- **PA-04:** verify draft/sample-data preview without publication, tenant branding and asset isolation, bounded transient-source retries including exhaustion, cancellation races (AC-12), and concurrent client idempotency/conflicts/expiry (AC-13). Unsupported callback requests must fail explicitly without acknowledgement of delivery (AC-17). Proposed details are in FR-15; refine them before implementation planning.
- **PA-05:** old supported request/template versions retain documented behavior; unsupported versions fail with actionable safe errors.
- **PA-06:** workload acceptance specifies hardware, queue depth, concurrency, source latency/failures, fonts, data shape, cold/warm state and sampling window. Publish results without excluding failures silently.

- **PA-07:** verify the configured model is queried with POST, the trusted x-account header and a QueryRequest matching a validated API fixture; map result.items as the record collection and keep result metadata separate. Confirm no automatic page traversal occurs. Test dependent sources, query failure, unsafe account/model overrides and known-incomplete results under the agreed completeness policy. Verify PDF pagination still repeats table headers. Parse result.items and the required metadata using query_response_schema.json. Test missing/wrongly typed envelope fields, empty arrays, preserved row order/nulls/numeric precision and model-specific row validation; do not require exactly 100 rows. Use real model fixtures to verify business-field mappings.

- **PA-08:** parse the supplied customers-list layout, resolve its customers model and bind returned result.items using the declared column keys. Under proposed A-13, verify First Name/Last Name/Email/Type/Status in order, City omitted, and no extra customerId column. Exercise records with absent/null fields under the agreed field policy and data exceeding one PDF page with repeated table headers. Query response example fields are model-specific: do not impose its AccountID/ColumnName fields on customer rows. Search metadata must not silently filter records, and sortable must not silently reorder them. Reject unsupported required layout constructs explicitly rather than dropping content.

## 8. Dependencies, risks and architecture handoff

Depend on internal application owners for data contracts, representative templates, tenancy and permissions; source owners for complete/private APIs; operations for queue/storage ownership and retention; product owner for scope and success criteria. Names remain unassigned.

Risks include incomplete data hidden by pagination, incorrect rounding, mutable API layouts, exposed upstream tenant selectors, queue submissions bypassing validation, SFTP/local custody incompatible with deletion promises, and renderer limits inconsistent with large reports. Mitigate through explicit decisions and the cited acceptance tests; no implementation is claimed.

[Architecture addendum](addendum.md) preserves technical direction, candidates and verification work. Resolve architecture-impacting product questions before treating this PRD as final. Architecture owns cloud/deployment, queue and storage providers, trusted identity mechanisms, metadata persistence, schema/selector/expression design, adapters, rendering libraries, fonts, security controls and proof-of-concept plans. No provider or library is selected here.

## 9. Open questions and reconciliation

Product owner is the decision owner until named delegates are supplied. Resolve in the user's requested order, one focused question at a time.

- **OQ-1 — Release scope (blocks delivery estimates):** local-file storage plus preview, branding, cancellation, retries and client idempotency are resolved; callbacks are deferred. Remaining optional items and whether the full source must-have set remains first-release scope are still open.
- **OQ-2 — Queue integration (blocks submission architecture):** direct producer or API-mediated queue; who configures it and how applications retrieve completion/results; retain or revise confirmed sync support.
- **OQ-3 — Layout authority (blocks template architecture):** retrieval via GET /forms/{name} is resolved. sample_form_layout.json supplies a concrete unwrapped flex/list layout object. Define its mapping to the spec’s bands contract and supported tag/props profile, GET encoding/wrapper guarantees beyond this example, publication/version ownership and how jobs pin layouts. A form/model version string does not establish API version selection semantics.
- **OQ-4 — Query data contract (blocks source mapping):** the response envelope and record path result.items are resolved by query_response_schema.json. Obtain model-specific fixtures, valid filter syntax, count/currentPage/pageSize semantics and default record limits/completeness guarantees. Pagination is deferred; optional-source policy remains open.
- **OQ-5 — Business values and presentation (blocks correctness acceptance):** numeric precision, rounding stage/mode, null/empty-report policy and language/font coverage using real examples.
- **OQ-6 — Identity (blocks security architecture):** tenant mapping, caller roles and job sharing between applications/operators.
- **OQ-7 — Retention/retries (blocks delivery contract):** storage custody/deletion authority, audit retention, client idempotency scope/window and retry policy details (both features are included); copied files cannot be revoked by the engine.
- **OQ-8 — Workloads and outcomes (blocks release criteria):** application names, representative volumes, concurrency, environment, operational owners and success metrics.

Spec reconciliation required, without editing the spec: confirmed local-file MVP storage supersedes object-storage-only assumptions, with SFTP/online storage deferred; queue-first integration must reconcile HTTP submission and sync semantics; layouts are retrieved through GET /forms/{name}; sample_form_layout.json uses a flex/list tree rather than the spec’s bands object, requiring an explicit compatibility mapping, while publication/version ownership remains open; future DB extensibility is compatible with deferred connector implementation. Promote preview, branding, cancellation, retries and client idempotency from spec should-have to MVP required; mark callbacks deferred when reconciling the spec later. The latest direction restores pagination deferral and selects POST /api/{name}/query. Reconcile source examples with that endpoint and required x-account header; the API reference does not prove the spec’s complete-single-response assumption. AC-14's API-only download/active-expiry proposal needs adjustment if local/SFTP consumers control access.

Nonblocking technical selections are deferred to the architecture owner (unassigned), to revisit before dependent stories are finalized; evidence-dependent capacities are deferred to the proof-of-concept owner (unassigned), to revisit before SLO and release commitment. Unassigned owners remain explicit, not completed handoffs.

## 10. Assumptions index

- **A-1:** pinned render dependencies, draft conflict and archival behavior — FR-7; OQ-3.
- **A-2:** own-job executors and tenant-wide administrators — FR-14; OQ-6.
- **A-3:** all-required, nonoverlapping sources with fail-on-incomplete behavior; pagination deferred; completeness of an individual query response remains unverified — FR-10; OQ-4.
- **A-4:** proposed exact-decimal, parameter/null and aggregate rules — FR-9; OQ-5; numerical detail in addendum.
- **A-5:** proposed grouping/empty-report/language defaults — FR-8; OQ-5.
- **A-6:** explicit export projections, precision fallback and formula/splitting exclusions — FR-4; OQ-5.
- **A-7:** shared durable jobs, sync continuation and separated availability — FR-11/12; OQ-2.
- **A-8:** logical expiry, active-stream stop and new-job-only retention changes — FR-13; OQ-7.
- **A-9:** retry budgets and client deduplication windows — FR-15; OQ-7.
- **A-10:** byte-identical determinism rather than solely equivalent rendered content — NFR-3; architecture proof-of-concept and product validation.
- **A-11:** explicit breaking-version migration policy — NFR-7; integration-owner validation.
- **A-12:** remaining unselected optional features stay uncommitted — §6; OQ-1.

- **A-13:** static list export mapping for visible columns, UI-only metadata, spacing and status presentation — UJ-2; OQ-3; PA-08.

## 11. Completion status

Full Fast-path draft prepared; open product decisions, source consistency checks and final editing remain. No `final` status or approval is asserted. Local-file MVP storage is resolved. Five additional MVP features are selected and callbacks deferred. POST /api/{name}/query is selected and API pagination is deferred; response parsing uses query_response_schema.json; clarify remaining model/filter/metadata semantics in OQ-4; other open decisions remain listed.
