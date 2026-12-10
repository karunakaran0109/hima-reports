# SPEC-1: Multi-Tenant Reporting Engine

Status: Revised draft — behavior gaps addressed; implementation choices remain open  
Last updated: 2026-09-24  
Source: Original product discussion and [BMad requirements review](../_bmad-output/reviews/spec-review-2026-09-23.md)

This revision adds proposed behavior contracts to close the review findings.
They are the working draft for implementation planning, not a record of user
approval or proof of implementation. Existing confirmed decisions remain in §2.
Review the [remaining decisions](#24-review-items) and
[acceptance criteria](#23-acceptance-criteria) before implementation detail.
Sections 7–14 together define the template and rendering contract.

## 1. Purpose

Build a cloud-hosted, multi-tenant reporting engine in Go for operational
documents such as invoices, purchase orders, sales orders, and pick lists.
Reports are defined by versioned JSON templates and populated from one or more
REST APIs returning JSON. The engine exports PDF, XLSX, and CSV.

The service generates documents; it does not implement the underlying invoice,
sales, purchasing, warehouse, approval, or accounting workflows.

## 2. Confirmed product decisions

- The primary implementation language is Go.
- Templates are JSON documents created and managed through APIs.
- Templates use a band-based layout model.
- Bands use flow layout by default, with rows and columns.
- Limited absolute positioning is allowed for bounded overlays and preprinted
  forms.
- Sanitized HTML blocks are supported within bands.
- Reports can combine data from multiple REST APIs returning JSON.
- API calls can depend on the output of earlier calls.
- Upstream API authentication is explicitly `none` for the MVP.
- Unauthenticated upstream APIs must be available only through a controlled
  private network.
- PDF, XLSX, and CSV are required output formats.
- Generated outputs are stored in tenant-isolated object storage.
- Output retention defaults to 24 hours and is configurable per tenant.
- Both synchronous and asynchronous generation are supported.
- Built-in, platform-controlled fonts are used in the MVP.
- Tenant-uploaded fonts are deferred.

## 3. Scope

### 3.1 Must have

- Isolate tenant templates, endpoints, assets, jobs, files, settings, quotas,
  execution records, and audit events.
- Create, validate, edit, publish, version, retrieve, and archive templates.
- Make published template versions immutable.
- Support these bands:
  - `documentHeader`
  - `pageHeader`
  - group header
  - `detail`
  - group footer
  - `summary`
  - `pageFooter`
  - `documentFooter`
- Support text, formatted fields, tables, images, barcodes, QR codes,
  sanitized HTML, lines, rectangles, spacers, and page breaks.
- Support grouping, totals, conditional visibility, page numbering, repeated
  headers, and deterministic pagination.
- Retrieve and normalize data from multiple REST data sources.
- Validate and execute dependencies between data sources.
- Support PDF, XLSX, and CSV exports.
- Support synchronous rendering for small reports and queued asynchronous jobs
  for larger reports.
- Accept work submitted by an external scheduler.
- Enforce configurable limits for execution time, source calls, source bytes,
  rows, pages, output size, and tenant concurrency.
- Keep workers stateless and horizontally scalable.
- Record job status, timing, tenant, requester, template version, renderer
  version, output format, and sanitized failure information.
- Prevent templates from calling arbitrary hosts.
- Protect upstream access against SSRF.
- Produce reproducible output given identical template, data, locale, fonts,
  configuration, and renderer version.

### 3.2 Should have

These features remain optional for the MVP. Their detailed contracts below apply
only when enabled; an MVP release must publish a capability list and reject
unsupported options at validation or submission. Implementation phases do not
promote optional features to mandatory. Internal duplicate-delivery protection,
execution records, error correlation IDs, and recovery remain mandatory even
when client idempotency, cancellation, retries, or distributed tracing are absent.

- Reusable template fragments.
- Locale-aware dates, numbers, currencies, and tenant time zones.
- Transient source-call retry policies.
- Preview using sample data.
- Tenant branding through registered assets and named styles.
- Job cancellation.
- Idempotency keys.
- Completion callbacks to registered endpoints.
- Structured validation errors with JSON paths.
- Correlation and trace IDs across API, queue, worker, and storage operations.

### 3.3 Deferred

- Visual drag-and-drop template designer.
- Tenant-uploaded fonts.
- Email delivery and direct printing.
- Scheduled-report definitions owned by this service.
- PDF encryption, signatures, and PDF/A.
- HTML and XML export.
- GraphQL, SOAP, database, or custom plugin data sources.
- Permanent document archival.
- Arbitrary executable code in templates.
- Browser-executed JavaScript.
- Automatic upstream REST pagination and optional/partial data sources.
- XLSX formulas, external workbook references, and automatic worksheet splitting.

## 4. Architecture

The system separates API traffic, metadata, data acquisition, expression
evaluation, layout, rendering, queueing, and output storage.

```mermaid
flowchart LR
    C["Client or job scheduler"] --> A["Reporting API"]
    A --> DB[(PostgreSQL)]
    A --> Q["Job queue"]
    Q --> W["Report worker"]
    W --> DB
    W --> D["Data orchestrator"]
    D --> E["Tenant endpoint registry"]
    D --> U["Private tenant REST APIs"]
    D --> X["Expression engine"]
    X --> L["Layout engine"]
    L --> P["PDF renderer"]
    L --> S["XLSX renderer"]
    L --> V["CSV renderer"]
    P --> O[(Object storage)]
    S --> O
    V --> O
    W --> DB
```

### 4.1 Reporting API

The stateless API is responsible for tenant-context validation, template and
endpoint management, report submission, synchronous routing, job status,
download routing and request validation; cancellation and client idempotency
apply when their optional capabilities are enabled.

### 4.2 Worker

Workers claim jobs, load immutable template versions, fetch source data,
evaluate expressions, construct layout or tabular projections, render output,
upload it, update job state, and emit operational telemetry.

### 4.3 PostgreSQL

PostgreSQL stores metadata and operational state, not generated document bodies.
Every tenant-scoped row has a non-null `tenant_id`.

### 4.4 Queue

The queue must support at-least-once delivery, acknowledgement or visibility
timeouts, delayed retries, delivery counts, and dead-letter handling. Queue
messages contain identifiers only. PostgreSQL remains the source of truth.

### 4.5 Object storage

Generated files and approved assets use tenant-scoped keys, for example:

```text
tenants/{tenant_id}/reports/{yyyy}/{mm}/{job_id}/{filename}
```

## 5. Tenant isolation

Client credential authentication is delegated to a trusted gateway, scheduler,
or deployment middleware. The reporting API must authenticate that trusted
boundary and reject direct access or forged tenant/caller headers. In-process
credential handling is out of MVP scope; authorization is mandatory.

The trusted context contains tenant ID, caller ID, and permissions. Deny access
without the operation's permission: endpoint administration, template editing,
template publication, report execution, or tenant-wide report administration.
Executors may inspect, download, or cancel only their own jobs; tenant report
administrators may do so tenant-wide. Neither role bypasses tenant isolation.
Asset administration follows template-edit permission. Audit administrative and
publication actions with the trusted caller identity; never trust body fields
for identity or permissions.

Each registered upstream endpoint must have an administratively verified tenant
boundary: a tenant-dedicated service/dataset, or an upstream-enforced tenant
restriction bound to the worker's connection or trusted configuration. Protected
tenant selectors cannot be replaced by parameters, expressions, paths, or query
values. A shared unauthenticated API that can return another tenant's data for an
arbitrary record ID is not eligible, even if its endpoint record is tenant-scoped.
Registration must record the isolation mechanism and reject unverified endpoints.

- Derive tenant context from trusted middleware or deployment configuration,
  not from an arbitrary request-body field or template expression.
- A worker loads the tenant from the persisted job.
- Repository methods require tenant ID.
- Compound keys and unique constraints include tenant ID where applicable.
- Use PostgreSQL row-level security if the operational model can enforce it
  consistently.
- Object and cache keys include tenant ID.
- Endpoint, asset, template, job, and output lookups are tenant-scoped.
- Tenant quotas are checked before and during execution.

The initial data model uses a shared database and schema. Higher-isolation
deployments may later route selected tenants to separate schemas or databases
without changing the public contract.

## 6. Template lifecycle

```text
draft -> published -> archived
```

- Drafts are editable.
- Publishing creates a numbered immutable version and stores a canonical
  definition hash.
- Editing a published template creates a new draft.
- Jobs reference an exact published version.
- Archived versions remain available to historical execution records but are
  unavailable for new jobs unless restored.

Publication atomically pins asset versions and hashes, expanded reusable fragments
when supported, resolved tenant style defaults, font bundle, and locale/time-zone
data versions. Updating these dependencies requires a new template version.
Referenced dependencies cannot be overwritten or deleted while retained template
versions require them. Runtime tenant locale/time-zone choices and renderer
configuration are resolved once per execution and recorded in its manifest.
Endpoint enablement and security policies are rechecked at execution; pinning
render dependencies never bypasses a revoked endpoint or permission.

Draft updates and publication require an expected revision; stale revisions
return conflict. Publication validates and commits the immutable definition and
its dependency manifest in one transaction. Archival blocks new submissions,
but already accepted jobs retain their resolved version.

## 7. Template model

The authoring and API form representation is the [report-tree contract](REPORT-TREE.md).
A report uses `type: "report"`, `mode: "report"`, named models, fields,
input variables, and a root `template` tree. Section band roles are declared at
`template.children[].props.region`. Paper dimensions and margins are read from
`template.props.reportPaper`. The [original sample forms](../testdata/report%20samples/)
are the reference examples.

The compiler normalizes the external tree into internal bands and nodes for layout.
Internal planning terms such as document header/footer and detail are not a second
authoring format. Source acquisition, publication and export settings belong to
the future job/report definition, not to a caller-supplied flat `bands` object.
Only the offline subset in the report-tree contract is currently executable.

### 7.1 Parameters

MVP parameter types are `string`, `integer`, `decimal`, `boolean`, `date`,
`datetime`, and `stringArray`. Parameters are validated before a job is queued.

Each parameter declares `required` (default false), `nullable` (default false),
and an optional typed default. Omission uses the default; without a default it
fails if required, otherwise resolves to null. Explicit null is accepted only
when nullable and never invokes a default. Unknown parameters are rejected.
Integers use signed 64-bit bounds; decimals follow §12.1. Numeric min/max and
string/array length constraints are checked before submission. Defaults must
pass the same validation. No implicit string-to-number or Boolean coercion is
allowed; decimals may use canonical decimal strings to preserve exact values.
Dates use YYYY-MM-DD; datetimes require an explicit UTC offset and normalize to
UTC. A date without a time is never shifted by the tenant time zone.

### 7.2 Report context

```json
{
  "parameters": {},
  "data": {},
  "tenant": {
    "id": "tenant-123",
    "locale": "en-US",
    "timezone": "UTC"
  },
  "execution": {
    "id": "job-456",
    "requestedAt": "2026-07-16T10:00:00Z",
    "generatedAt": "2026-07-16T10:00:01Z"
  }
}
```

The root keys `parameters`, `data`, `tenant`, and `execution` are reserved.
Source mappings can write only below explicitly approved `data` paths.
`requestedAt` and `generatedAt` are fixed at acceptance for the execution and
never read from the wall clock during evaluation or retries. Actual worker and
completion timestamps belong to operational metadata, outside report content.

## 8. Band and layout model

Flow layout is the default. Supported containers are `row`, `column`, `stack`,
`table`, and `overlay`. Dimensions support `pt`, `mm`, `cm`, `in`, percentages,
flexible remaining width, and automatic height. Internally, dimensions are
normalized to points; one inch is 72 points.

Column widths are resolved in this order:

1. Remove container padding and gaps.
2. Allocate fixed widths.
3. Allocate percentage widths.
4. Apply minimum and maximum constraints.
5. Divide the remainder between flexible columns.
6. Reject unresolved overflow.

Absolute positioning is permitted only inside a bounded band or overlay.
Variable content in an absolute element must declare bounded dimensions and an
overflow policy.

Supported overflow policies are `wrap`, `clip`, `shrink`, `ellipsis`, and
`error`. Flow text and table cells default to `wrap`; absolute text defaults to
`error`; images default to `contain`; barcode and QR overflow defaults to
`error`.

### 8.1 Grouping and totals

A detail band declares one collection and an ordered list of group keys, each
with a scalar type, ascending/descending order, and null placement (default
last). Nested groups follow key order. Rows are stably sorted by those keys,
using code-point order for strings; equal keys preserve source array order.
Objects and arrays cannot be group keys. Each key boundary closes inner groups
before outer groups and opens outer groups before inner groups.

Aggregates explicitly name `report` or a group level as their scope. They use
all rows in that scope, independent of pagination or presentation visibility;
filtering must occur before grouping. Group headers appear before the first row,
footers after the last row, and a `repeatOnPage` header repeats on continuation
pages without creating another group or recalculating totals. Empty collections
create no groups. Report summaries use the empty-aggregate rules in §12.1.

## 9. Elements

MVP element types:

| Type | Purpose |
|---|---|
| `text` | Literal text and interpolation |
| `field` | Typed and formatted values |
| `table` | Repeating tabular content |
| `image` | Registered PNG or JPEG asset |
| `barcode` | Local one-dimensional barcode |
| `qrcode` | Locally encoded QR code |
| `html` | Sanitized HTML fragment |
| `line` | Horizontal or vertical line |
| `rectangle` | Border or filled region |
| `spacer` | Explicit spacing |
| `pageBreak` | Forced PDF page break |

Initial barcode formats are Code 128, Code 39, EAN-13, EAN-8, UPC-A, and ITF.
Barcode values are validated before layout. QR codes are generated locally.

Images are referenced by registered asset ID. Remote report-data images are
disabled by default. SVG is deferred until a secure normalization process is
designed.

## 10. HTML subset

Allowed tags are `p`, `br`, `strong`, `b`, `em`, `i`, `u`, `ul`, `ol`, `li`,
`table`, `thead`, `tbody`, `tr`, `th`, `td`, and `span`.

Allowed styling is limited to font weight and style, text decoration and
alignment, controlled font sizes, colors, padding, and simple borders.

Scripts, event handlers, frames, forms, embedded objects, remote stylesheets,
CSS positioning, CSS expressions, arbitrary remote images, and unsupported
attributes are rejected. Sanitized HTML is converted to internal layout nodes;
the MVP does not use a browser renderer.

## 11. Fonts and styling

Templates refer to logical font families: `sans`, `serif`, `mono`, and
`barcode-text`. The runtime maps those names to versioned, licensed, identical
font files on every worker. Templates cannot reference filesystem paths or font
URLs. Missing glyphs produce a validation or rendering error.

Style precedence is:

1. Renderer defaults.
2. Tenant defaults.
3. Template named style.
4. Element overrides.
5. Conditional overrides.

## 12. Expressions

Expressions are read-only and sandboxed. They support property and array access,
comparisons, Boolean logic, arithmetic, null coalescing, conditional expressions,
approved collection operations, and formatting.

Required MVP built-ins are `sum`, `count`, `min`, `max`, `average`, `round`,
`abs`, `coalesce`, `contains`, `startsWith`, `endsWith`, `upper`, `lower`,
`trim`, `formatDate`, `formatNumber`, and `formatCurrency`.
The baseline uses en-US and UTC; optional tenant locale/time-zone support
expands that profile without changing arithmetic or required formatting functions.

Expressions cannot access files, environment variables, network connections,
reflection, shells, JavaScript, or arbitrary Go functions. Enforce limits on
expression length, syntax depth, operation count, collection size, and total
evaluation time.

### 12.1 Numeric and missing-data semantics

JSON numeric tokens must be parsed without passing through binary floating
point. The draft numeric profile supports exact base-10 values up to 38
significant digits and 18 fractional digits; overflow or unsupported scale
fails, never silently truncates. Addition, subtraction, multiplication, and
`sum` preserve exact values within that profile. Division and `average` round
to 18 fractional digits using half-even; `round(value, scale, mode)` permits an
explicit half-even or half-up mode. Division by zero fails with
`EXPRESSION_FAILED`. Financial templates must state the business rounding
stage (per line or after aggregation) and scale explicitly. Display formatting
never changes the numeric value consumed by totals or another renderer.

`count([])` and `sum([])` return zero; `min`, `max`, and `average` of an empty
collection return null. Numeric aggregates reject null or nonnumeric members;
templates must explicitly filter or coalesce them. Missing property/array access
fails unless guarded by a defined existence check or null-safe access. Null-safe
access produces null; `coalesce` can replace it. Arithmetic and ordering on null
fail, equality with null is explicit, and conditional visibility requires a
Boolean. Add `exists` and null-safe access to the language contract; evaluate
Boolean short-circuit and conditional branches lazily. No truthy coercion.

### 12.2 Reproducibility contract

Reproducibility means byte-identical files for an identical execution manifest:
published template/dependency hashes, normalized parameters and complete data,
fixed report timestamps, locale/time-zone data, renderer/font versions, output
format, and resolved configuration. Canonicalize PDF identifiers and creation
metadata and XLSX archive entry order/timestamps. Randomness and wall-clock
functions are unavailable to templates. Deterministic encoding is a library
proof-of-concept gate; a library that cannot satisfy it cannot be selected.

Live REST calls are not a data snapshot and may change between executions or
between sources. Record canonical input hashes for diagnostics; do not promise
replay from hashes or retain full source bodies by default. Determinism tests
use supplied fixtures and a fixed manifest. Cross-source business consistency
requires an upstream snapshot/as-of token propagated through declared parameters;
without it the report reflects the values observed during that acquisition.

## 13. Data sources

The MVP supports REST requests and JSON responses. `GET`, `POST`, `PUT`, and
`PATCH` may be configured; `DELETE` is prohibited. Mutating-looking methods are
allowed only for explicitly registered read/query endpoints.

Templates reference tenant-scoped endpoint records instead of complete URLs:

```json
{
  "id": "invoice",
  "endpointId": "invoice-service",
  "method": "GET",
  "path": "/v1/invoices/{{ parameters.invoiceId }}",
  "authentication": { "type": "none" },
  "response": {
    "target": "data.invoice",
    "selector": "$"
  }
}
```

An endpoint record contains a base URL, allowed methods, allowed path prefixes,
timeouts, maximum response size, enabled state, and explicit authentication type.

Before each call, the worker:

1. Loads the endpoint using tenant ID and endpoint ID.
2. Confirms it is enabled and configured with authentication type `none`.
3. Resolves and validates the path template and query parameters.
4. Rejects path traversal and user-controlled authority components.
5. Checks method and path allowlists.
6. Resolves and validates every destination address.
7. Applies connection, request, and response-size limits.
8. Rejects redirects by default. An explicitly enabled redirect policy permits
   at most three hops, all on the registered scheme, host, and port, with an
   unchanged method; revalidates path, destination IP, tenant selectors, and
   every allowlist at every hop, including same-host redirects.
9. Verifies and parses JSON.
10. Maps the selected value into the approved context target.

### 13.1 Dependency execution

Data sources form a directed acyclic graph. Template validation rejects missing
dependencies and cycles. Execution computes dependency levels, runs independent
sources at the same level concurrently within a per-job limit, and starts the
next level after required dependencies succeed.

Every source is required in the MVP. Reject identical or ancestor/descendant
mapping targets at validation; no implicit merge is permitted. Independent
sources write isolated result slots that are committed in declaration order
only after the level succeeds. A failed source cancels outstanding sibling
calls, skips dependents, and fails the job; no partial document is published.

Each source declares a result shape and required fields/types after selection.
Missing selectors, unexpected object/collection shapes, missing required fields,
and disallowed nulls fail with `SOURCE_MAPPING_FAILED`. Optional fields must
explicitly permit null and use the expression rules in §12.1. Empty arrays are
valid when the contract allows them; they are distinct from missing data.

### 13.2 Retry policy

When the optional source-retry capability is enabled, safe requests may retry
network timeouts and HTTP 429, 502, 503, and 504 using
bounded exponential backoff with jitter. Respect `Retry-After` within the job
deadline. Non-idempotent requests are not retried unless explicitly declared
safe. The draft default is three total attempts; without this capability there is one
attempt per call. Retries and recovery attempts consume the same cumulative call,
byte, and duration budgets. Endpoint administrators, not templates, attest that
query methods are safe to replay, including after worker failure. A request that
may have side effects and lacks replay safety is rejected at registration.

### 13.3 Authentication limitation

MVP upstream authentication is explicitly `none`. This is acceptable only for
private, non-public endpoints protected by network policy and restricted egress.
The connector remains behind an authenticator interface so workload identity,
OAuth client credentials, private-key JWT, mTLS, or API keys can be added later.

### 13.4 Source completeness

Automatic cursor, offset, and link pagination is deferred. Each registered query
contract must return the complete requested dataset in one bounded response.
Registration records how completeness is assured: an enforced unpaginated
contract or an explicit completeness/continuation field whose selector is checked.
A continuation token, a false completeness flag, a total-count mismatch, or an
unverifiable paginated contract fails with `SOURCE_INCOMPLETE`; never render only
the first page as a successful report. Providers must expose a complete query
endpoint or the template must request a bounded dataset that it can return
completely. Completeness beyond the response contract requires upstream testing.

## 14. Pagination and rendering

The renderer pipeline is:

```text
template JSON
  -> validated template AST
  -> data-bound element tree
  -> styled layout tree
  -> measured layout tree
  -> paginated document or tabular projection
  -> format renderer
```

PDF uses a measurement pass followed by placement and drawing. The engine first
reserves the repeated page header and footer, then places bands and detail rows.
When the next element does not fit, it closes the current page, starts a new one,
repeats configured headers, and continues. `keepTogether`, `allowSplit`,
`minimumRowsWithHeader`, `pageBreakBefore`, and `pageBreakAfter` influence the
decision. An element too large for an empty page must split, shrink, clip, or fail
according to its explicit policy.

Header/footer reservations and margins must leave positive body height. Pagination
must consume content on each ordinary page or fail with `LAYOUT_OVERFLOW`;
explicit page breaks are consumed once, and page limits apply to blank pages too.
Explicit breaks take precedence at element boundaries. `allowSplit=false` and
`keepTogether=true` prevent splitting; if content cannot fit an empty page, only
an explicitly permitted shrink/clip policy may recover, otherwise fail.
`minimumRowsWithHeader` is a hard constraint: an impossible combination fails
rather than silently dropping the constraint. Report page totals use a bounded
second pass with reserved number width; unstable layout fails.


The third-party PDF implementation must stay behind an internal adapter. Library
selection is not finalized and requires a proof of concept covering Unicode,
font embedding, deterministic text measurement, multipage tables, images,
barcode/QR quality, 500-page memory behavior, and independent PDF validation.

XLSX uses a renderer adapter and streaming mode above a configured row threshold.
Document headers map to title/metadata rows, detail bands to worksheet rows,
groups to grouped or subtotal rows, and summaries to totals. Page-only visual
elements can be omitted or mapped to print headers and footers when compatible.

CSV is a data projection rather than a visual rendering. The template selects a
collection and columns. CSV excludes images, HTML formatting, codes, page bands,
shapes, and positioning. Output streams through Go's `encoding/csv` and protects
against spreadsheet formula injection by default.

### 14.1 Export projections and empty data

PDF bands and XLSX/CSV projections share typed input and evaluated business
values. `exports.xlsx` explicitly declares worksheets with unique names, one
collection per sheet, ordered columns, selectors, types, labels, and optional
metadata/subtotal/summary rows. Multiple or nested detail collections require
separate explicit projections; do not infer joins or flattening. `exports.csv`
declares one collection and ordered columns. A requested format without its
required projection fails validation. Unsupported elements are rejected unless
the format rules explicitly permit omission (for example PDF page decorations
in tabular exports); such omissions appear in validation diagnostics.

XLSX preserves Boolean, text, and representable numeric types. A decimal that
cannot round-trip exactly under the selected workbook numeric profile is written
as canonical decimal text; declared `numericOnly` columns fail instead. Dates
have explicit formatting and datetimes normalize to the execution time zone.
CSV has explicit column formatting, UTF-8 encoding, a header row, and consistent
quoting. Both formats use evaluated totals, never generated spreadsheet formulas.
Formula-looking source text stays text in XLSX and is neutralized in CSV.

A valid empty collection produces CSV column headers, XLSX column headers and
configured metadata/summary rows, and PDF document bands plus a default “No data”
message (template-customizable). Missing, null, and noncollection selections fail;
there is no implicit conversion to an empty array. Any null scalar export value
requires a nullable column; it emits an empty cell/field by default. Hard workbook
limits for rows (including headers), columns, cells, and sheet names are validated
against the pinned renderer profile and enforced while streaming. Exceeding any
limit fails with `EXPORT_LIMIT_EXCEEDED`; never truncate or silently split sheets.

## 15. Job processing

Every accepted sync or async request creates a durable execution record and job
ID before work starts. Both modes use the same authorization, quotas, execution
state machine, leases, output storage, and audit rules. Sync waits for a bounded
response window; it does not bypass the queue/recovery contract. Work known to
exceed synchronous limits returns `202 Accepted` with its job ID and status URL.
If the response window or sync-only thresholds are exceeded after work starts,
return the same `202` response and continue that execution asynchronously; never
submit a second job or restart source acquisition just to change response mode.
Global execution limits still fail the job. Client disconnect does not cancel it.
A completed sync response returns the job ID and authorized download route.

Execution states (optional cancellation transitions apply only when enabled):

```text
accepted -> queued -> running -> uploading -> completed
accepted/queued/running/uploading -> failed
accepted/queued -> cancelled
running/uploading -> cancel_requested -> cancelled
```

`completed`, `failed`, and `cancelled` are terminal execution states. Output
availability is separate: `available -> expired`. Expiry never rewrites execution
success. State changes use guarded database transitions and the current lease
fencing token; a stale or duplicate worker cannot publish or overwrite a result.
Only the committed output pointer is downloadable; attempt objects stay private.

### 15.1 Optional cancellation

Cancellation and completion compete in a single guarded database transition.
If cancellation wins, completion is forbidden, source/render/upload work is
stopped cooperatively, and partial or uploaded attempt objects are cleaned up.
If completion wins, cancellation returns conflict and leaves the completed job
intact. Repeated cancellation of a cancelled job succeeds idempotently; a request
for a failed job returns conflict. `cancel_requested` is a durable acknowledgement,
not proof of completed cleanup. Recovery finalizes stale cancellation requests.
The API documents whether cancellation is supported; unsupported requests fail
explicitly and do not create a false acknowledgement.

### 15.2 Optional client idempotency

When enabled, `Idempotency-Key` is scoped by tenant, caller, and operation. The
same key and equivalent normalized request returns the original job; a different
request hash returns conflict. Hash inputs include the exact published version,
validated/defaulted parameters, format, and requested render options. Concurrent
submissions are serialized by a database uniqueness constraint. No implicit
regeneration occurs for failed, cancelled, or expired results.

The deduplication window is fixed at acceptance to the greater of seven days and
the configured output retention plus one day. A minimal key/hash/job tombstone
survives until that deadline even if detailed job metadata is removed. An expired
output returns the original job with `outputAvailability=expired`; download returns
`410 Gone`. A tombstoned unavailable job also returns `410 Gone`, never new work.
After the key window ends, reuse may create a new execution; document this boundary
and use a new key for intentional reruns. Worker duplicate protection remains
mandatory regardless of whether client idempotency is enabled.

### 15.3 Recovery and retention

Job creation and queue publication use a transactional outbox or equivalent
reliable handoff. Leases cover `running`, `uploading`, and `cancel_requested`.
Recovery fences the old owner before reclaiming a job. Persist attempt IDs and
upload intent before uploading; checksum/size verification and a guarded commit
publish at most one output. Recovery may adopt a verified complete attempt object,
otherwise remove it and retry within the original deadline and attempt budget.
Partial uploads and orphan objects are swept using upload-intent/attempt records;
they do not depend on a completed output row for cleanup. Retries never extend the
original job deadline. Exhausted recovery fails the job with a sanitized reason.

Output retention is resolved and fixed per job at acceptance, starts at the
successful completion timestamp, and defaults to 24 hours. Tenant setting changes
apply to new jobs. Every download checks tenant/caller permission and `expiresAt`
before serving any bytes, regardless of physical cleanup lag. MVP downloads pass
through the authorized API; direct reusable object URLs are not exposed. A stream
must stop at expiry. Expired output returns `410 Gone`; unavailable nonterminal
output returns conflict. Physical deletion is asynchronous and retryable, while
logical access denial takes effect at the expiry boundary.

## 16. Public API outline

Base path: `/api/v1`

| Operation | Endpoint |
|---|---|
| Create template | `POST /templates` |
| Update draft | `PUT /templates/{templateId}/draft` |
| Validate draft | `POST /templates/{templateId}/draft/validate` |
| Publish version | `POST /templates/{templateId}/publish` |
| Register endpoint | `POST /endpoints` |
| Submit async job | `POST /report-jobs` |
| Render synchronously | `POST /reports:render` |
| Get job | `GET /report-jobs/{jobId}` |
| Cancel job | `POST /report-jobs/{jobId}/cancel` |
| Download output | `GET /report-jobs/{jobId}/output` |

The identity and authorization contract is in §5. Submission responses include
job ID and a status URL; status separates execution state from output availability.
Validation errors return 400, missing trusted identity 401, insufficient permission
403, and tenant-hidden or nonexistent resources 404. Revision/state/idempotency
conflicts return 409; expired output returns 410. Optional unsupported capabilities
return 422 with `CAPABILITY_UNSUPPORTED`. Async acceptance and sync continuation
return 202; successful sync completion returns 200. Resource-specific limits use
stable error codes and never expose internal details.

## 17. Data model

The initial PostgreSQL model contains:

- `tenants`
- `tenant_report_limits`
- `report_templates`
- `report_template_versions`
- `data_endpoints`
- `report_assets`
- `report_jobs`
- `report_job_outputs`
- `report_source_executions`
- `audit_events`
- `outbox_events`

All tenant-owned records carry `tenant_id`. Template versions store the JSONB
definition, schema version, canonical SHA-256, compatibility marker, validation
result, version number, and publication metadata. Outputs store content type,
size, checksum, renderer identity/version, optional page/row counts, and expiry.
Jobs also persist caller identity, immutable execution manifest, original deadline,
resolved budgets, lease token, attempt count, and output availability. Durable
upload intents/attempt records are mandatory; add idempotency tombstones when
client idempotency is enabled. These records remain tenant-scoped. Store fixed report timestamps
separately from actual execution timings.

Detailed DDL is intentionally deferred until review resolves the queue provider,
tenant identity boundary, draft/version representation, and row-level-security
strategy.

## 18. Error model

Errors use stable machine codes, safe messages, correlation IDs, and sanitized
details. Candidate codes include:

- `TEMPLATE_INVALID`
- `PARAMETER_INVALID`
- `TEMPLATE_NOT_FOUND`
- `TEMPLATE_VERSION_NOT_FOUND`
- `ENDPOINT_NOT_FOUND`
- `ENDPOINT_NOT_ALLOWED`
- `SOURCE_TIMEOUT`
- `SOURCE_HTTP_ERROR`
- `SOURCE_RESPONSE_TOO_LARGE`
- `SOURCE_JSON_INVALID`
- `SOURCE_MAPPING_FAILED`
- `EXPRESSION_FAILED`
- `LAYOUT_OVERFLOW`
- `UNSUPPORTED_GLYPH`
- `BARCODE_INVALID`
- `RENDER_FAILED`
- `OUTPUT_TOO_LARGE`
- `JOB_LIMIT_EXCEEDED`
- `JOB_CANCELLED`
- `INTERNAL_ERROR`
- `SOURCE_INCOMPLETE`
- `EXPORT_LIMIT_EXCEEDED`
- `CAPABILITY_UNSUPPORTED`
- `OUTPUT_EXPIRED`
- `STATE_CONFLICT`
- `IDEMPOTENCY_CONFLICT`

External errors never expose internal URLs, stack traces, storage keys, response
bodies, or future credentials.

## 19. Security

- Register endpoint origins administratively; never accept arbitrary origins in
  templates.
- Block loopback, link-local, metadata endpoints, and unapproved network ranges.
- Protect against DNS rebinding by validating resolved addresses at connection
  time and controlling redirects.
- Restrict worker egress at the network layer.
- Sanitize HTML with a strict allowlist.
- Decode and validate uploaded images; limit pixels and decompressed size.
- Treat all XLSX values as typed values; reject formulas and external references
  in MVP templates. Never interpolate source strings into executable formulas.
- Escape CSV values that could trigger spreadsheet formulas.
- Bound JSON depth, template size, HTML size, expression cost, source sizes,
  rows, pages, output size, duration, and concurrency.
- Do not log full report data, customer information, source responses, document
  bodies, future tokens, or secrets.

Enforce a per-job memory budget across parsed JSON, expression collections,
layout nodes, decoded images, and renderer buffers. Each stage checks its own
allocation/node budgets before expansion. Job execution must be isolated in a
memory-limited process/container (or equivalent enforceable boundary); a killed
job cannot kill unrelated tenants' active executions. Worker scheduling admits
jobs only when memory reservations and tenant concurrency permit them. A process
termination is reconciled to failure or bounded recovery, never left running.

## 20. Suggested initial limits

| Limit | Draft default |
|---|---:|
| Template JSON | 2 MB |
| Parameters payload | 256 KB |
| Data sources per report | 20 |
| Concurrent source calls per job | 5 |
| Single source response | 10 MB |
| Total source data | 50 MB |
| Source timeout | 10 seconds |
| Total job duration | 5 minutes |
| Detail rows | 100,000 |
| PDF pages | 1,000 |
| Output file | 100 MB |
| Image pixels | 25 million |
| HTML fragment | 1 MB |
| Expression operations | 100,000 per job |
| Total source-call attempts, including retries | 60 |
| Per-job memory | 512 MiB |
| Parsed JSON depth | 64 |
| Parsed JSON nodes | 1,000,000 |
| Expanded layout nodes | 1,000,000 |
| Aggregate decoded image bytes | 128 MiB |
| Recovery attempts | 3 total |
| Sync response window | 2 seconds |

These values require performance validation and remain configurable globally and
per tenant. Tenant settings may lower platform ceilings but cannot raise format,
security, or platform hard caps. Memory limits include streaming buffers and
intermediate allocations; input-size limits alone are insufficient. Attempt and
byte counters are cumulative across retries and recovery. Sync admission thresholds
must be published deployment settings; crossing them uses §15 continuation.

## 21. Observability and reliability

Track API latency, queue wait, job duration and state, source latency/failures,
validation errors, render failures, pages/rows, output bytes, resource use,
tenant throttling, upload duration, and cleanup lag. Avoid high-cardinality metric
labels such as job IDs and raw tenant IDs.

Use structured logs and mandatory error correlation IDs. When the optional
tracing capability is enabled, propagate trace context across submission, queueing,
template load, source acquisition, evaluation, layout, rendering, upload, and
completion. Logs follow the same redaction rules with or without tracing.

Scale API instances by request load and workers by queue depth, oldest-message
age, CPU, and memory. PDF, XLSX, and CSV may use separate worker pools. Enforce
tenant fairness so one tenant cannot monopolize capacity.

An execution is marked completed only after verified upload and guarded
publication. Expiration cleanup is
batched, retryable, and idempotent. Metadata can outlive generated files according
to a separate audit-retention policy.

## 22. Implementation phases

The phases below inherit §3 capability priorities. Optional retries, cancellation,
client idempotency, and tracing do not become mandatory by appearing here. Run the
rendering proof of concept before committing the complete layout implementation.

1. Foundation: Go services, configuration, telemetry, PostgreSQL, queue, object
   storage, health endpoints, and local development environment.
2. Template management: JSON Schema, parser, validation, drafts, immutable
   publication, archival, and example templates.
3. Endpoint registry and orchestration: endpoint CRUD, SSRF controls, REST/JSON,
   mappings, DAG execution, retries, cancellation, and diagnostics.
4. Expression and layout engine: evaluator, functions, styles, units, flow
   layout, tables, groups, overflow, absolute overlays, and pagination.
5. PDF: library proof of concept, adapter, fonts, drawing, images, barcodes, QR,
   HTML conversion, validation, and visual regression tests.
6. XLSX and CSV: adapters, XLSX streaming/styles, CSV projection/streaming, and
   formula-injection protection.
7. Jobs and operations: submission, outbox, claiming, state transitions,
   cancellation, upload, status/download APIs, idempotency, DLQ, reconciliation,
   expiry, quotas, and rate limiting.
8. Hardening: tenant-isolation, SSRF, sanitizer, malformed content, exhaustion,
   duplicate delivery, termination, load, soak, dashboards, alerts, and runbooks.

## 23. Acceptance criteria

- Invoice, purchase-order, sales-order, and pick-list templates require no custom
  Go code.
- One report combines at least three REST sources, including a dependent call.
- One published template version can produce PDF, XLSX, and CSV.
- PDF headers and footers repeat correctly without row overlap or loss.
- Barcodes and QR codes pass independent scanner tests.
- HTML renders without active content.
- Published output is reproducible under the documented determinism inputs.
- Tenant-isolation tests cover templates, endpoints, jobs, files, cache keys,
  object paths, and duplicate queue delivery.
- SSRF tests cover loopback, link-local, metadata services, redirects, DNS
  changes, path traversal, and unapproved private ranges.
- Output expiry follows tenant retention.

### 23.1 Gap-closing acceptance scenarios

| ID | Scenario and observable result |
|---|---|
| AC-01 | Forged identity headers and cross-tenant record selectors are rejected; executors cannot access another caller's jobs; administrators remain tenant-bound. |
| AC-02 | Decimal fixtures including `0.1 + 0.2`, half-even ties, per-line versus final rounding, null values, empty aggregates, overflow, and divide-by-zero produce the specified values/errors in every format. |
| AC-03 | Omitted, defaulted, null, unknown, out-of-range, and mistyped parameters follow §7.1 before any job is accepted. |
| AC-04 | Overlapping source targets fail validation; reordered concurrent completions yield identical data; a required source failure cancels siblings and produces no downloadable partial output. |
| AC-05 | Continuation tokens, incomplete counts, missing selectors, wrong shapes, and null collections fail explicitly; complete empty collections produce the specified empty exports. |
| AC-06 | Changed/deleted asset and fragment versions cannot alter an existing publication; fixed manifests yield byte-identical PDF, XLSX, and CSV across workers. |
| AC-07 | Nested groups, equal-key ordering, page-spanning groups, hidden rows, and empty collections retain correct aggregate scope and header/footer behavior. |
| AC-08 | Zero body height and impossible pagination constraints fail in bounded time; oversized content never causes an unbounded empty-page loop. |
| AC-09 | Multiple XLSX collections require explicit sheets; decimals preserve exact value or fail numeric-only columns; row/column/cell limits fail without truncation; formulas and external references are rejected. |
| AC-10 | Sync response-window overrun returns 202 with the original job; disconnect does not create or cancel an execution; global-limit overrun fails it. |
| AC-11 | Duplicate delivery and stale leases cannot publish twice; forced termination during upload and after upload/before commit is reconciled; orphan and multipart data are cleaned. |
| AC-12 | When cancellation is enabled, cancel-versus-complete races have exactly one winner; stale cancel_requested jobs terminate and no cancelled attempt becomes downloadable. |
| AC-13 | When idempotency is enabled, concurrent equivalent requests share one job, changed requests conflict, expired results do not regenerate, and key-window expiry permits documented reuse. |
| AC-14 | Downloads and active streams stop at logical expiry even with deletion paused; execution remains completed and availability becomes expired. |
| AC-15 | Same-host redirect port/path/scheme/method changes fail policy; permitted redirects revalidate destination IP and tenant binding at every hop. |
| AC-16 | Small inputs expanding beyond memory/node/image budgets fail within their isolated job; another tenant's concurrent job continues. |
| AC-17 | The published MVP capability list matches API/schema behavior; unsupported optional features fail explicitly and receive no false acknowledgement. |

### 23.2 Performance validation

Draft performance targets on agreed reference hardware:

| Scenario | Target |
|---|---:|
| 100-line PDF | p95 under 3 s excluding source latency |
| 1,000-line PDF | p95 under 10 s excluding source latency |
| 100,000-row CSV | under 30 s |
| 100,000-row XLSX | under 90 s |
| Job submission | p95 under 300 ms |
| Queue to worker start | p95 under 10 s at normal load |
| Successful jobs | at least 99.5%, excluding source-data failures |

These targets must be re-baselined after the rendering proof of concept.

## 24. Review items

Behavior gaps now have draft contracts in §§5–15 and acceptance scenarios in
§23.1. The following evidence and implementation choices remain open; this update
does not claim they were approved or tested.

**Product and numeric profiles**

- Validate the proposed decimal precision/scale, half-even default, empty-report
  behavior, seven-day deduplication minimum, and single-response source limitation
  against representative customer reports. Business rounding stays explicit in
  each template; this engine does not determine accounting policy.
- Decide the release's optional capability list from §3.2. Callback support needs
  registration, authentication, delivery/retry, and SSRF contracts before enablement.
- Confirm mandatory language coverage, font licenses, and missing-glyph behavior.

**Infrastructure and identity integration**

- Select cloud/deployment target, queue delivery/lease semantics, and object store.
- Specify how the trusted boundary authenticates to the API and supplies verified
  identity/permission claims; demonstrate upstream tenant isolation for every
  supported deployment topology.
- Finalize relational DDL, publication transactions, row-level-security ownership,
  and connection-pool strategy within the required tenant boundaries.
- Set audit/source-execution metadata retention separately from output retention;
  preserve idempotency tombstones for their promised windows.

**Rendering and data dependencies**

- Select expression implementation and selector syntax; publish a complete JSON
  Schema and renderer capability profile implementing these behavioral contracts.
- Select the sanitizer and exact HTML-style grammar; preserve the strict subset.
- Select PDF, XLSX, barcode, and QR implementations only after measured proofs of
  concept, scanner tests, independent PDF validation, and determinism checks.
- Verify font measurement, memory enforcement, large workbook behavior, and
  1,000-page PDFs at the proposed platform caps; the earlier 500-page proof of
  concept is an intermediate benchmark, not evidence for the full page limit.

**Operational validation**

- Validate resource budgets, sync admission thresholds, tenant fairness, reference
  hardware/load profiles, and performance targets under concurrent tenants.
- Specify safe normalized filenames and Content-Disposition encoding; downloads
  must obey §5 authorization and §15.3 logical expiry regardless of storage choice.
- Confirm recovery and garbage-collection timing objectives and operational alerts.

## 25. Review history

| Date | Status | Notes |
|---|---|---|
| 2026-07-16 | Draft | Consolidated from the referenced design conversation; third-party dependency claims remain unverified. |
| 2026-09-24 | Revised draft | Integrated the BMad review gaps into behavior contracts and AC-01–AC-17; preserved original confirmed decisions and optional scope; provider/library choices and numeric/resource profiles still require validation. |
