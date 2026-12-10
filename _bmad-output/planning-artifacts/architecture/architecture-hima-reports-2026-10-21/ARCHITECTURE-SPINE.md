---
name: Hima Reports
type: architecture-spine
purpose: build-substrate
altitude: feature
paradigm: Hexagonal modular service with a deterministic rendering pipeline
scope: Internal multi-tenant report generation and its integration boundaries
status: draft
created: 2026-10-21
updated: 2026-10-21
binds: [FR-1, FR-2, FR-3, FR-4, FR-5, FR-6, FR-7, FR-8, FR-9, FR-10, FR-11, FR-12, FR-13, FR-14, FR-15]
sources:
  - ../../../../.specs/SPEC.md
  - ../../../../.specs/api_swagger.json
  - ../../../../.specs/query_response_schema.json
  - ../../../../.specs/sample_form_layout.json
  - ../../prds/prd-hima-reports-2026-09-26/prd.md
  - ../../prds/prd-hima-reports-2026-09-26/addendum.md
  - ../../prds/prd-hima-reports-2026-09-26/decisions.md
companions: []
---

# Implementation Architecture — Hima Reports

This document fixes implementation boundaries and shared contracts. **Draft for implementation planning:** marked assumptions are proposed defaults, not user approvals. Gates G1–G6 prevent affected production integrations or business behavior from shipping before validation; isolated development and contract tests may proceed. No renderer, performance target, or production deployment has been tested.

Latest user direction overrides conflicting source text: local files first; preview, branding, cancellation, retries and client idempotency included; callbacks, SFTP/online output, database source connectors and automatic API pagination deferred. PDF page layout and repeated table headers remain required. The original spec and reference JSON files are unchanged.

## Design Paradigm

**Hexagonal modular service.** Core code owns jobs, validated template plans, typed data, layout and export projections. Adapters own HTTP, PostgreSQL queue/metadata and filesystem IO. One repository and one shared core; independently deployable control and execution processes, not independently designed microservices.

```mermaid
flowchart TD
  Client[Internal application] --> Ingress[HTTP or queue ingress adapter]
  Ingress --> App[Submission and job application services]
  App --> Core[Domain contracts and ports]
  Exec[Execution coordinator] --> Core
  Exec --> Pipeline[Normalize - bind - evaluate - layout or project]
  Pipeline --> Core
  Adapters[Forms HTTP / Query HTTP / PostgreSQL / Local files / Renderers] --> Core
```

Arrows mean source-code dependencies. Wiring lives only in executable composition roots; core imports no transport, queue, database or renderer-vendor packages.

## Invariants & Rules

### AD-1 — Shared core and extension boundaries [ASSUMPTION]

- **Binds:** all FRs and adapters.
- **Prevents:** each output or queue provider implementing its own execution semantics.
- **Rule:** application services own orchestration; domain contracts define Queue, JobRepository, TemplateRepository, FormSource, DataSource, OutputStore and FormatRenderer ports. The compiler alone defines ReportPlan/v1; renderers consume its evaluated representations. Adapter packages never invoke one another. Source connectors and output backends are separate capabilities; using PostgreSQL for metadata does not enable database report sources.

### AD-2 — Trusted context before resource lookup [ASSUMPTION]

- **Binds:** FR-3/5/6/14; AC-01/15.
- **Prevents:** accepting a forged tenant or selecting another account through layout/query input.
- **Rule:** ingress constructs TrustedContext(tenantId, callerId, permissions) from an authenticated deployment boundary; never from report body fields. Map tenant to upstream x-account in operator-owned configuration. All repository, cache, artifact and upstream lookups require that tenant. Proposed role policy: execute permission for submission; own-job read/cancel/download, tenant-report-admin for tenant-wide access; template-edit/publish and asset-admin are separate permissions. Queue producers receive a tenant-bound submission identity, not database owner access. No API or queue ingress may be exposed until the boundary is configured and negative tests pass (G1).

### AD-3 — One submission contract and durable queue [ASSUMPTION]

- **Binds:** FR-6/11/15; PA-02; AC-10/11/13.
- **Prevents:** sync, HTTP, and queue entry points bypassing validation or generating different jobs.
- **Rule:** define SubmitReport/v1 with clientRequestId, idempotencyKey, parameters, format (pdf/xlsx/csv), and mode. The discriminated render variant requires reportKey and forbids previewKey; the preview variant requires previewKey and forbids reportKey. Both forbid additional request fields. Trusted identity is transport metadata. No URLs, x-account overrides, arbitrary paths, raw SQL or executable code in this envelope. reportKey resolves to a tenant-owned published ReportDefinition revision; previewKey resolves to an immutable private PreviewDefinition owned by the caller (AD-14). HTTP POST /api/v1/report-jobs and a restricted database enqueue function accept the same envelope and run the same validation rules. A queue request is durably received before full validation and exposes receipt status; only validated requests become accepted jobs. Malformed/unsupported requests become rejected receipts with safe errors, not poison-message loops. HTTP may validate immediately but uses the same service. Receipts and jobs correlate by clientRequestId.

Initial queue is a PostgreSQL inbox plus jobs table, claimed using short row-lock transactions with SKIP LOCKED. Durable polling is authoritative; notifications are an optional optimization. Direct producers can execute the enqueue function only, which derives tenant/caller from provisioned database identity; they cannot write jobs, change payloads or spoof identity. G1 must validate this mapping before direct publication. Alternate broker ingress must translate into the same durable inbox, acknowledge only after persistence, and never mutate job state directly.

### AD-4 — Single state owner and fencing [ASSUMPTION]

- **Binds:** FR-12/15; AC-11/12.
- **Prevents:** duplicate workers completing or cancellation losing to a stale writer.
- **Rule:** JobService alone mutates state through tenant-scoped compare-and-swap repository transactions. Use accepted → queued → running → uploading → completed; failures from nonterminal processing states → failed; accepted/queued → cancelled; running/uploading → cancel_requested → cancelled. A monotonically increasing lease token fences every attempt write and final commit; expiry alone grants no ownership. Claim, heartbeat, retry scheduling and completion check current token. No database transaction spans network or render work. completed/failed/cancelled are terminal; availability is separate (none/available/expired). Cancellation and completion serialize against the same job row. Repeated cancellation is idempotent; completed/failed cancellation conflicts. Recovery finishes stale cancel_requested jobs and cleans attempt artifacts. Attempts have separate started/succeeded/failed/abandoned states. A retryable failed or abandoned running/uploading attempt is fenced and atomically moved back to queued with incremented attempt number, resumePhase and nextEligibleAt; it never passes through terminal failed. Claim predicates require queued, nextEligibleAt reached, remaining attempt/deadline budget, and tenant capacity. The upload-resume phase runs intent reconciliation before rerendering. Backoff jobs are queued and can be cancelled immediately. Only nonretryable errors, original deadline expiry or exhausted attempts transition to failed. A live source retry stays inside its running attempt; it is not a job retry.

### AD-5 — Idempotency and bounded retries [ASSUMPTION]

- **Binds:** FR-6/11/15; AC-11/13.
- **Prevents:** duplicate submissions becoming duplicate work or retries changing the requested version.
- **Rule:** unique key is tenant + caller + fixed operation report.generate.v1 + idempotencyKey, independent of endpoint or queue. Hash only envelope version, mode, the mode-specific reportKey/previewKey, parameters and format; exclude clientRequestId, transport and sync wait preferences. The central canonicalizer sorts object keys, preserves array order, distinguishes omitted/null fields and normalizes exact numeric spellings without float conversion. The definition’s typed business validation is shared across transports; numeric type/scale constraints are applied before job acceptance. Receipt correlation uniqueness is tenant + caller + clientRequestId. A retry with a new correlation ID but the same key/hash attaches an alias to the existing receipt/job. Reusing a correlation ID with a different key or hash conflicts. Receipt alias, idempotency claim and job association are one transaction; only the unique owning receipt can enqueue the job. Persisted rejected receipts are reused within their deduplication window; a corrected request needs a new key/correlation ID. Retain alias tombstones for the same window, returning gone when detailed results are unavailable. Check existing key before resolving mutable configuration; equal requests reuse the original receipt/job, conflicting content returns conflict. New keys pin the resolved definition and policy revision once. Never regenerate failed/cancelled/expired results under a retained key. Draft window: greater of seven days or retention plus one day; preserve a minimal key/hash/result tombstone until expiry (G4).

Draft source retries: three total attempts for attested read-only calls on transport failure or HTTP 429/502/503/504, bounded backoff and Retry-After within original job deadline. Query POST must be administratively attested replay-safe before retries or recovery refetch. Non-replay-safe sources are rejected for this MVP. Worker recovery has a separate three-attempt maximum. Cumulative source-call/byte/time counters survive attempts; retries cannot reset quotas or extend the deadline. Cancellation prevents new calls and retries.

### AD-6 — External form authority, immutable local snapshots [ADOPTED endpoint; ASSUMPTION lifecycle]

- **Binds:** FR-1/7/15; AC-06; PA-01.
- **Prevents:** retries silently fetching changed forms or reporting acting as an unrequested upstream editor.
- **Rule:** FormSource issues GET /forms/:name with tenant-configured x-account against a registered origin; :name is a path segment, URL-encoded and allowlisted. Accept the supplied unwrapped JSON object profile; other text wrappers require an explicit adapter decoder, never guessed nested paths. Reject invalid JSON or unsupported layout profiles before data/render work.

External forms own authoring. Proposed local draft/import → validated → published → archived lifecycle owns immutable imported revisions and ReportDefinitions. Import fetches the remote form, validates and hashes exact source bytes, normalizes and pins assets/styles/fonts/profile and query definitions. Render jobs reference a published local revision; first use without an imported revision fails with TEMPLATE_VERSION_NOT_FOUND, not an implicit publish. Refresh imports a new draft; upstream POST/PUT/DELETE are never used by render jobs. Preview may import a private draft snapshot without publication. Form version strings are recorded claims, not authoritative immutable IDs; canonical source and dependency hashes are authoritative. Lifecycle is gated by G2.

### AD-7 — One normalization boundary for tree and bands [ASSUMPTION]

- **Binds:** FR-1/2/8; PA-08.
- **Prevents:** list forms and band reports using incompatible binding, units or pagination.
- **Rule:** compiler owns two explicit input profiles: form-tree-v1 for the supplied flex/list object and band-report-v1 for the source spec. Detect by required root shape; reject mixed or unknown shapes. Both normalize into ReportPlan/v1; runtime renderers never interpret external JSON directly. The same schema package owns field-presence and typed Value/v1 rules specified below. Define normalized bands documentHeader/pageHeader/groupHeader/detail/groupFooter/summary/pageFooter/documentFooter with ordered nodes, named sources, typed expressions, styles and export projections. Node tags are text, field, row, column, table, image, barcode, qrcode, sanitizedHtml, line, rectangle, spacer, overlay, pageBreak. Immutable plan bytes and profile version are recorded in publication.

For the customer sample: flex direction column becomes ordered flow; gap md resolves to 8pt in profile v1. The list title/description becomes document header text once; visible columns become a detail table with repeating PDF column headers. First Name, Last Name, Email, Type and Status remain in declared order; City is omitted; customerId is identity metadata, not an added column. status is plain text unless a versioned branding style defines a safe presentation. Ignore only enumerated UI capabilities search/sortable/displayModes (record diagnostics); default table is supported, compactList rendering requires a future profile. Never derive filters, ordering or network calls from these UI flags. Unsupported renderable tags/properties fail validation. This profile is a proposed interpretation of the supplied example, not a guarantee of general form compatibility (G2).

### AD-8 — Query definitions and envelope parsing [ADOPTED contracts; ASSUMPTION source binding]

- **Binds:** FR-3/9/10; AC-03/04/05/15; PA-07.
- **Prevents:** per-renderer queries, misreading metadata as records or imposing the sample's model fields universally.
- **Rule:** ReportDefinition owns named SourceDefinitions: alias, connectorKind, endpointId, modelName, dependencies, typed QueryRequest binding, itemContractId and completenessPolicyId. Layout aliases resolve to these definitions; a list dataSource must match the declared model and version claim. A configured QueryRequest schema binds validated parameters/earlier source values into literal JSON; no string template execution or invented filter grammar. If no complete source definition exists, reject publication. Model version is not transmitted as an undocumented API parameter.

REST connector sends POST /api/:name/query with configured x-account, props/filter/orderBy and only explicitly configured pageSize/pageNum. No automatic pagination or next-link traversal. Decode result as object with required items array, integer count/currentPage/pageSize, selectedProps array and properties object. Use QueryResultEnvelope/v1, a derived contract retaining the supplied required envelope fields and types, rather than globally applying the reference’s model-specific positional schemas. Preserve metadata separately from rows. Validate properties entries only against the source’s versioned model metadata contract; do not require the example model’s property names for other models. Missing/wrong types fail SOURCE_MAPPING_FAILED; empty items is a valid empty dataset. Decode numbers losslessly, preserve null, field case and row order. Raw JSON is converted by the pinned item contract: dates/datetimes only from declared fields, never guessed from string contents. Persist SourceResult/v1 with tagged Value/v1 values, not by re-decoding arbitrary JSON after recovery. The supplied draft-04 schema's 100 positional schemas are model-specific evidence, not a universal 100-row contract. Validate records against SourceDefinition.itemContractId; never require AccountID/ColumnName in customer records merely because the reference describes them. selectedProps elements are not assumed strings; metadata is never executable template code.

### AD-9 — Deterministic acquisition and completeness gate [ASSUMPTION]

- **Binds:** FR-3/10; AC-04/05.
- **Prevents:** completion order changing data, hidden partial success or accidental multi-page scope expansion.
- **Rule:** SourceDefinitions form a cycle-free graph; reject duplicate/ancestor-overlapping data targets. Every source is required in the draft MVP. Fetch independent nodes concurrently within a job limit, write isolated result slots, commit a level in declaration order and start dependents only after success. A failed source cancels siblings and fails the job. Map rows to data[alias] and metadata to sourceMeta[alias]; business expressions may read only approved data/parameters, not transport metadata.

A completeness profile must declare a verified complete bounded query or explicit response-count semantics and checks; unknown profile fails registration. count/currentPage/pageSize have types but no proven meanings in the provided schema. Do not infer that omitted pageSize means unlimited. Known truncation fails SOURCE_INCOMPLETE; no page fetch is added as recovery. Hold real API rollout behind G3 rather than calling an unknown dataset complete. A supplied upstream snapshot token may be bound as data, but cross-source consistency is not promised without upstream support. Persist each successfully validated source snapshot privately under the job; retries reuse it and never mix fresh data into an already acquired slot. Source-call recovery before a slot is committed may refetch; diagnostic manifests distinguish those attempts.

### AD-10 — Shared value and expression semantics [ASSUMPTION]

- **Binds:** FR-2/4/8/9; AC-02/03/07/09.
- **Prevents:** PDF totals differing from CSV/XLSX or implicit numeric coercion.
- **Rule:** shared Value is null/bool/text/date/datetime/integer/decimal/array/object. Integer uses signed 64-bit; Decimal is a base-10 coefficient and scale, never float64. Proposed numeric profile: 38 significant digits, 18 fractional digits; exact add/subtract/multiply within bounds, overflow error; division/average half-even to scale 18; explicit round permits half-up or half-even. Business scale and rounding stage must be declared, not guessed from currency. Validate the profile with G4 fixtures before financial use. Parameters distinguish omitted/defaulted/explicit-null; unknown keys and implicit coercion fail.

Evaluator has no clock, filesystem, network or arbitrary code access; bounded AST/collection/operation budgets. sum/count of empty input are zero; other empty aggregates null; reject null/nonnumeric numeric members unless explicitly filtered/coalesced. Missing access fails except explicit null-safe/existence operations. Visibility is Boolean; grouping uses typed keys, stable input-order ties, declared group/report scope, and aggregates over filtered rows independent of visibility/page breaks. Date is calendar-only; datetime is offset-bearing and normalized to UTC. Value/v1 wire encoding is centrally defined as tagged objects: null uses {"kind":"null"}; bool/text/date/datetime use kind and value (date YYYY-MM-DD, datetime UTC RFC3339); integer value is a base-10 string; decimal uses kind, coefficient string and integer scale; arrays have kind and ordered items; objects have kind and a fields map. Omitted fields remain absent, distinct from explicit null. Canonical snapshots use UTF-8, sorted object keys, original array order and these exact tags; SHA-256 is over that canonical encoding. Persist and restore decimal coefficient/scale unchanged. Preview normalization, source parsing and recovery share this codec and round-trip fixtures. Required formatted output uses pinned locale/time-zone data; baseline en-US/UTC is a draft profile, language coverage is G4.

### AD-11 — One evaluated plan, separate output adapters [ASSUMPTION]

- **Binds:** FR-2/4/8; AC-07/08/09; PA-08.
- **Prevents:** spreadsheet export reverse-engineering drawn PDF or inconsistent data selection.
- **Rule:** bind and evaluate once into EvaluatedReport/v1. PDF consumes measured/paginated document nodes; XLSX/CSV consume typed TabularProjection/v1 with explicit collections, columns, metadata and totals. Form-tree list generates one common column projection; CSV is one selected list, XLSX one sheet per explicitly selected list. Band reports require explicit export projections; reject missing/ambiguous projections. No implicit joins/flattening. Empty PDF emits document bands and No data; CSV/XLSX emit headers and configured summaries (draft defaults, G4).

PDF layout owns measurement, repeated headers, keep/split/overflow decisions and bounded total-page second pass. Require positive body height and measurable progress; impossible constraints fail, never silently drop rows. Keep all listed spec elements behind the shared node contract; HTML is parsed/sanitized to allowed internal nodes, never browser/JavaScript execution. Registered PNG/JPEG and locally generated barcode/QR only; missing glyphs fail. XLSX preserves typed values, writes exact decimals as text when numeric round-trip fails (numeric-only columns fail), and rejects formulas/external references. CSV neutralizes spreadsheet formula prefixes in text while preserving numeric meaning. Hard format caps fail without truncation or automatic splitting. PDF/XLSX implementations, sanitizer, fonts and barcode/QR libraries remain G5 selections; adapters must pass fixtures before release.

### AD-12 — Local storage is private, attempt-based and fenced [ADOPTED backend; ASSUMPTION access]

- **Binds:** FR-5/12/13; AC-11/14; PA-03.
- **Prevents:** half-written downloadable files, stale-writer overwrite or path traversal.
- **Rule:** OutputStore owns one operator-configured persistent local root. Derive relative keys from opaque tenant/job/attempt IDs; never use form names, parameters or filenames as paths. Enforce root containment, prohibit symlink escapes, and restrict directory permissions. The initial host exclusively mounts this volume for engine processes; consumers receive an authorized download route, not raw filesystem paths (G1 proposed custody model).

Before writing, persist attempt/upload intent. Write a unique private temporary file, close and flush it; rename within the same filesystem to an immutable attempt-specific key, then flush parent metadata and verify size/hash. JobService commits the pointer only if lease/state/cancellation guards still match. No shared final filename that a stale worker can overwrite. DB completion can only reference a verified existing file; private attempt files are never served before commit. On crash, reconcile intents: adopt a verified attempt under a new fenced transaction or delete and retry. Upload intents have writing, ready, adopting, published, delete_claimed and deleted states. A single database transaction locks the job and intent in that order to CAS ready→adopting under the current lease; recovery verifies only after acquiring this claim. Guarded job completion and adopting→published occur in the same commit. Cleanup may CAS an unreferenced ready intent or a stale writing intent to delete_claimed only when the attempt is fenced and no live adoption owns it; adopting/published are never swept as orphans. Expired published output deletion requires an expiry-specific claim after access denial. Publication refuses delete_claimed/deleted intents. Interrupted adoption is reconciled under a new lease before release to ready or deletion; interrupted deletion is retried idempotently. Untracked files are quarantined only after proving no intent exists for the generated key and exceeding cleanup grace; writers must persist intents before creating files. Sweep partial/orphan files without relying on a completed output row. Local-filesystem durability/rename behavior must be exercised on the chosen production volume (G6).

### AD-13 — Fixed manifests, retention and download boundary [ASSUMPTION]

- **Binds:** FR-7/12/13/15; AC-06/14.
- **Prevents:** expiry rewriting success, live setting changes altering retries or diagnostics leaking data.
- **Rule:** at acceptance pin definition revision, limits, retention, timestamps, output format and policy profile. At acquisition complete pin plan/dependency hashes, source snapshot hashes and renderer/font identity. Templates receive fixed report timestamps, never wall-clock values. Retry uses those pinned inputs; a new intentional run gets a new job. Byte-identical PDF/XLSX metadata/archives is a G5 gate, not an asserted capability.

expiresAt = committed completion time + pinned retention (default 24 hours). Job success remains completed when availability expires. Download service checks tenant/caller/expiry on every request and stops active streams at expiry; cleanup can lag but access cannot. Consumer-held copies cannot be revoked. Metadata retention is separate; idempotency tombstones obey AD-5. Private source snapshots and unpublished attempt files expire by job deadline plus bounded cleanup grace, never log their bodies; successful output retention does not imply permanent replay storage. Ops must configure cleanup grace and audit retention before deployment (G6).

### AD-14 — Preview, branding and synchronous execution share the path [ADOPTED capabilities; ASSUMPTION behavior]

- **Binds:** FR-11/15; AC-10/12/13/17; PA-04.
- **Prevents:** preview bypassing quotas/security or sync producing untracked output.
- **Rule:** POST /api/v1/preview-definitions creates an immutable, caller-owned PreviewDefinition from a draft layout snapshot reference, its profile, source definitions and raw sampleSets keyed by alias. The definition must include every required alias and validate samples through the same item contracts/Value codec; prohibit live source fetching and source completeness checks against external APIs for these explicit fixtures. Return previewKey, content hash and expiry; the normalized source results, layout and branding hashes participate in that resource hash. Submission pins this resource; referenced data is retained through job completion/cleanup even if unused preview definitions expire. Idempotency hashes previewKey, so changing samples requires a new PreviewDefinition and key. Preview creation uses tenant-admin/own-draft authorization, payload limits and isolated decoding. preview is a job using that isolated draft and explicit sample SourceResults, with no live business-data fetch and no publication. It uses the same compiler, limits, permissions and renderers. Branding is tenant-owned registered assets and named styles, content-hashed and pinned with a definition. No user font uploads. Missing assets fail validation rather than fetching arbitrary URLs.

POST /api/v1/reports:render submits the same render job and waits up to a configured sync budget; completed returns 200 with job/output routes; timeout returns 202 and the same job ID. Disconnect does not cancel. Queue-first application requests poll receipt/job status and use authorized downloads; callbacks are deferred. Cancellation/idempotency/retries are enabled in MVP; a release capability manifest describes unselected fragment/locale/tracing features and rejects unsupported requests instead of silently degrading them.

### AD-15 — Operational isolation and deployment envelope [ASSUMPTION]

- **Binds:** NFR-1/4/5/6; AC-16; PA-06.
- **Prevents:** local paths becoming unavailable after rescheduling or one render killing all jobs.
- **Rule:** first production topology is one Linux execution/storage host with durable volume and PostgreSQL, plus optional control replicas that route downloads to the owning host. The complete per-job acquisition, response decoding, snapshot normalization, evaluation, layout and rendering pipeline runs in a subprocess under enforced memory/CPU/time limits; the coordinator only passes bounded job references/control messages and performs lease/publication transitions. It never buffers source bodies or decoded rows. Compiler/import and preview-definition validation also run as bounded subprocess work with input-size/depth caps. Workers use attempt-scoped ports; every shared-state mutation still passes JobService guards. The coordinator remains outside the per-job limit. Admission reserves memory and enforces per-tenant concurrency/fairness before starting subprocesses. On volume unavailability mark storage unhealthy and stop admissions; never fall back to temporary filesystem storage. This topology is not host-high-availability and cannot claim multi-host execution. Adding hosts requires shared storage or host-affinity routing and recovery semantics, not copying node-local paths into a queue.

Separate dev/test/prod databases, storage roots, tenant mappings and credentials. Migrations are ordered and compatible with running worker contract versions; unsupported jobs/plans are rejected, never reinterpreted. Graceful shutdown stops claims, drains bounded work, releases/lets leases expire, and reconciles on restart. Monitor queue age, active/cancelled/stale jobs, source/render errors, resource rejection, disk space, cleanup lag and orphan counts with redacted logs/correlation IDs. Back up metadata and durable snapshots/files consistently; test restoration and missing-file reconciliation before rollout. Recovery time/data-loss objectives, thresholds and hardware targets require G6 measurement; draft PRD numbers are not guarantees.

### AD-16 — Shared egress policy for all upstream fetches [ASSUMPTION]

- **Binds:** FormSource, DataSource, asset import; NFR-1; AC-15.
- **Prevents:** one adapter permitting destinations another rejects, including same-host redirect or DNS-rebinding bypass.
- **Rule:** one outbound HTTP policy owns registered scheme/host/port, method and normalized path allowlists, permitted private address ranges, request/response byte limits and timeouts. Reject user-controlled authority, path traversal, loopback, link-local, metadata and unapproved addresses. Validate DNS answers and the actual address at connection time, preserve allowed hostname verification for TLS, and never fall back to an unvalidated resolved address. Endpoint registration requires an explicit upstream tenant-isolation contract; x-account is routing data, not authorization proof.

Redirects are disabled in MVP for both forms GET and query POST; return a sanitized source error on 3xx, never silently forward headers or change method. Network egress enforces the same approved destinations; no render process can fetch arbitrary URLs. Asset ingestion follows registered source policy or local validated upload, not remote URLs embedded in forms. Bound decoded image pixels, decompressed bytes, JSON depth and total acquisition allocations as well as wire bytes. AC-15 fixtures include same-host changed port/path/scheme, DNS changes, traversal and disallowed private ranges. Credentials for future sources remain outside templates and this unauthenticated REST profile.

## Consistency Conventions

These names and shapes are owned centrally; version changes require compatibility fixtures before adapters change.

| Contract | Canonical shape / owner |
| --- | --- |
| SubmitReport/v1 | clientRequestId, idempotencyKey, parameters, format, mode plus exactly one reportKey/previewKey by mode; JobService validates; transport supplies TrustedContext |
| Receipt | tenant, caller, clientRequestId, requestHash, received/rejected/accepted, optional jobId, safe error; JobService owns |
| ReportDefinition | immutable revision ID, form snapshot hash, inputProfile, SourceDefinitions, branding refs, export rules, numeric/layout profile; TemplateService owns |
| PreviewDefinition | immutable caller-owned draft/profile, source contracts and normalized sampleSets; content hash and retention; TemplateService owns |
| QueryResultEnvelope/v1 | result.items plus required typed metadata; source-specific item and metadata contracts; query adapter normalizes |
| SourceResult/v1 | alias, rows ordered Value objects, metadata with count/currentPage/pageSize/selectedProps/properties, input hash, completeness status; orchestrator owns |
| ReportPlan/v1 | source aliases, bands, typed expression AST, style/asset refs and tabular projections; compiler owns schema, version, fixture set |
| ExecutionManifest | job, tenant, definition/plan versions and hashes, fixed report timestamps, policies, source snapshots, renderer identity; JobService alone finalizes |
| OutputRef | opaque outputId, storageBackend, relativeKey, storageHostId, mediaType, size, SHA-256, expiresAt; storage creates, JobService publishes |
| Error | code, safeMessage, correlationId, retryable, optional sourceAlias/validationPath; internal logs may add sanitized detail, never raw bodies or credentials |
| Identifiers and time | opaque server-generated job/attempt/output/revision IDs; caller IDs from trusted mapping; RFC3339 UTC timestamps; exact decimal serialized as coefficient/scale, not float |

Proposed local API: receipt lookup by clientRequestId, GET /api/v1/report-jobs/:jobId, POST /api/v1/report-jobs/:jobId/cancel, GET /api/v1/report-jobs/:jobId/output. Tenant lookup comes from context. HTTP rejection codes follow the PRD; queue producers retrieve equivalent receipt errors. Missing or unauthorized cross-tenant IDs return indistinguishable not-found responses. Response schemas and the enqueue function signature must be generated from the central contract package before parallel adapter implementation; transports must not invent envelopes independently.

## Stack

Cold-start pins, observed from official sources on 2026-10-21; proposals where not user-selected. Code/lockfiles own exact dependencies after bootstrap.

| Name | Version |
| --- | --- |
| Go toolchain and standard library | 1.27.3 |
| PostgreSQL metadata and initial durable queue [ASSUMPTION] | 18.6 |

Go is confirmed; the exact toolchain pin is a seed. Use the official Go module/server layout as the starter, with cmd and internal packages; no application-framework starter is required. PostgreSQL driver, decimal package, PDF/XLSX libraries, HTML sanitizer and barcode/font packages are intentionally not bound before G5 verification. CSV uses the standard library plus explicit spreadsheet-injection protection. Production images must pin tested immutable digests at bootstrap; no floating latest tags.

Evidence: [Go stable release feed](https://go.dev/dl/?mode=json), [official Go module layout](https://go.dev/doc/modules/layout), [PostgreSQL supported versions](https://www.postgresql.org/support/versioning/), [PostgreSQL queue-style row locking](https://www.postgresql.org/docs/18/sql-select.html), [Go lossless JSON-number decoding](https://pkg.go.dev/encoding/json#Decoder.UseNumber), [CSV package](https://pkg.go.dev/encoding/csv). These verify availability and primitives, not this service's throughput, completeness or durability. PostgreSQL-backed queue fit is an architectural inference from its documented locking primitive, not a vendor queue guarantee.

## Structural Seed

```mermaid
flowchart LR
  App[Internal application] --> API[Control API]
  App --> Enqueue[Restricted enqueue function]
  API --> DB[(PostgreSQL receipts jobs definitions)]
  Enqueue --> DB
  DB --> Coord[Execution coordinator]
  Import[Limited import subprocess] --> Form[Private forms API]
  API --> Import
  Coord --> Worker[Limited job subprocess]
  Worker --> Query[Private query API]
  Worker --> Disk[(Private persistent local files)]
  Coord --> DB
  API --> Download[Owning-host download service]
  Download --> Disk
```

```text
cmd/report-api/        control and download composition
cmd/report-worker/     coordinator and job-subprocess entry points
internal/contracts/    versioned transport, plan and value schemas
internal/domain/       jobs, definitions, policies and port interfaces
internal/application/  submission, publication, execution and recovery
internal/compiler/     form-tree/band profiles to ReportPlan
internal/render/       shared evaluation, measurement, pagination, projection
internal/adapters/     forms, query, postgres, localfiles, format vendors
migrations/            tenant-safe durable metadata and queue changes
testdata/              source copies, contract, layout and failure fixtures
```

Ownership seed: tenants own definitions/assets/jobs/receipts; a definition revision has source configurations and immutable dependencies; a job pins one definition, has attempts and source snapshots, and at most one published output. Every child relation and uniqueness constraint includes tenant identity. Datastore row security may add defense, but never replaces tenant-scoped repository APIs; pool context must reset per transaction if enabled.

## Capability → Architecture Map

| Capability / Area | Lives in | Governed by |
| --- | --- | --- |
| FR-1/7 templates, FR-15 preview/branding | FormSource, TemplateService, compiler | AD-6/7/14; PA-01/04/08 |
| FR-2 Sales Order and FR-8 layout | compiler, evaluation and layout pipeline | AD-7/10/11; AC-07/08 |
| FR-3/10 source acquisition | SourceDefinitions, query adapter, orchestrator | AD-8/9; AC-04/05/15; PA-07 |
| FR-4 formats; FR-9 values | typed evaluation, projections, format adapters | AD-10/11; AC-02/03/09 |
| FR-5/13 local output/retention | OutputStore, download, cleanup | AD-12/13/15; AC-14; PA-03 |
| FR-6/11 queue/sync | submission, inbox, receipt API | AD-3/5/14; AC-10/13; PA-02 |
| FR-12 recovery; FR-15 cancel/retry | JobService, coordinator, reconciliation | AD-4/5/12; AC-11/12 |
| FR-14 security | trusted ingress, repositories, safe egress | AD-2/8/12/16; AC-01/15 |
| NFRs and feature manifest | deployment policy and shared contracts | AD-1/13/14/15; AC-06/16/17; PA-05/06 |

## Deferred and implementation gates

Deferral does not permit independent implementations to choose different contracts: the named owner must update the shared profile/schema and fixtures before dependent work merges. The document remains draft until architecture-critical assumptions are ratified; the following targeted gates do not justify inventing business facts.

| Gate / owner | Required before | Evidence or decision |
| --- | --- | --- |
| G1 — integration/security owner | any real ingress or download deployment | Ratify DB-enqueue vs API access and polling; tenant/caller provisioning and upstream account isolation; private-volume/API-only download custody and shared DNS/destination/redirect denial; demonstrate denied cross-tenant access |
| G2 — template/compiler owner + product owner | live form publication or Sales Order implementation | Ratify local import/publication lifecycle; verify GET transport with sample; publish ReportPlan/v1, Value/v1 canonical snapshot codec, QueryResultEnvelope/v1, discriminated submission/PreviewDefinition contracts and both input schemas, concrete Sales Order fixture and flex/list mapping (md spacing, hidden columns/status behavior); expected version semantics |
| G3 — source owner | live report query registration | Actual customer/Sales Order response fixtures, filter grammar, count semantics, bounded completeness evidence and POST replay attestation; no automatic pagination workaround |
| G4 — product owner + value-contract owner | business totals or retention/deduplication commitments | Validate proposed decimal/null/grouping/empty-data/language profiles, role scope, retry/key windows; freeze named policy profiles and shared fixtures |
| G5 — rendering owner | vendor bindings and full export stories | Verify current versions/licenses and pin chosen libraries/fonts; prove Unicode measurement, multipage tables, scanner quality, HTML safety, XLSX/CSV precision and size limits, identical-input determinism; no current vendor selection claimed |
| G6 — operations owner | production rollout or scaling commitments | Validate persistent volume failure/restore, subprocess limits, reference workloads, SLOs, RTO/RPO, quotas, alert/cleanup/audit-retention settings; ratify single-host limitation or revise storage topology |

Future adapters: SFTP/online storage, additional brokers and database data sources must pass existing port conformance and ownership rules. Completion callbacks, automatic API page traversal, uploaded fonts and visual designer remain deferred. Unselected fragments, tenant locale expansion and tracing are not implicit release commitments. Detailed DDL indexes, deployment tooling and renderer algorithms belong to their implementation modules after gates; they may not change state ownership, identity propagation or shared representations.
