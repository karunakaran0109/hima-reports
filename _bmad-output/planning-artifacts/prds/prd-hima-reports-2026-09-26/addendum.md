# Architecture handoff — working notes

User-contributed technical direction, 2026-09-27. These notes preserve depth
without selecting providers, transports, libraries, or credentials.

- Layout retrieval is confirmed as GET /forms/{name}; data retrieval uses
  POST /api/{name}/query. Both require x-account. Immutable version resolution
  and ownership of template management remain open.
- Multiple sources are required. Provide an extension boundary for PostgreSQL,
  MySQL and other database connectors later. Database credentials, query safety,
  tenant boundaries and connection management need a future connector contract;
  REST authentication `none` must not implicitly apply to databases.
- Output storage is configurable across local files, SFTP and online stores such
  as S3. User decision: local files ship in MVP; SFTP and online stores are deferred. Who configures destinations and how applications access local outputs remain open.
  Architecture must reconcile stateless workers, tenant access, credentials,
  publication/recovery, expiry and downloads for each supported backend.
- A consuming application submits through a simple initial queue. Allow additional
  queue options later. Product decision pending: producer trust, submission boundary,
  message contract and result retrieval. At-least-once handling, durable acceptance,
  cancellation and synchronous compatibility require explicit reconciliation.

These are design inputs, not an approved adapter design or evidence of provider
capabilities. See the PRD for product requirements and source discrepancies.


## Source technical depth retained for architecture

The full source remains .specs/SPEC.md. These are inherited candidate mechanisms,
not newly approved architecture: PostgreSQL shared tenant-scoped metadata, optional
RLS with consistent pooling, stateless workers, reliable outbox handoff,
at-least-once queue processing, leases/fencing, attempt/upload-intent records,
guarded publication and orphan cleanup. Compare them with the final queue and
storage custody contracts; do not assume a single provider.

Template contract depth: schema versioning, validation phases, sandboxed expression
limits, selector choice, HTML tag/style allowlist, image decoding limits, font
licensing/coverage, bounded overlays, pagination constraint precedence and explicit
worksheet/CSV projections. Retain source error codes and safe error semantics while
reconciling non-HTTP queue failures. API outline alone does not specify a queue
message protocol.

Proposed numeric profile (A-4, unapproved): 38 significant digits, 18 fractional
digits, exact base-10 parsing, half-even division/average, explicit half-up or
half-even rounding, empty sum/count zero and other empty aggregates null.
Business rounding stage remains a product decision. Proposed A-5 baseline is
en-US/UTC, empty CSV/XLSX headers and PDF No data; stable group-key ordering and
scope rules require representative grouping fixtures.

Proposed A-9 defaults: three source attempts when retries enabled, minimum
seven-day client deduplication or output retention plus a day (whichever greater).
Retries and client idempotency are confirmed MVP features; these policy defaults remain unapproved.

Source §20 caps are candidate settings: 2 MB template, 256 KB parameters,
20 sources, five concurrent source calls, 10 MB/source and 50 MB total data,
10-second source timeout, five-minute job duration, 100,000 rows, 1,000 PDF pages,
100 MB output, 25 million image pixels, 1 MB HTML, 100,000 expression operations,
60 source attempts, 512 MiB/job, depth 64 and one million JSON/layout nodes,
128 MiB decoded images, three recovery attempts, two-second sync response window.
All require workload and memory validation; none is demonstrated capacity.

Required evidence before selections: deterministic font measurement/embedding,
Unicode coverage and licensing, byte-level determinism if A-10 is adopted,
multipage tables and independent PDF validation, scanner-quality barcode/QR,
large-workbook streaming with exact-value behavior, memory isolation and
1,000-page tests. A 500-page benchmark alone does not establish the larger cap.
Validate redirects, upstream tenant binding, image/HTML safety, crash points,
expiry and backend cleanup. Publish reference hardware/load and results.

Existing market research in input-landscape.md is background only. Vendor claims
do not validate this engine's requirements, nominate a dependency or change scope.


## Confirmed MVP capability update

Preview, branding, cancellation, retries and client idempotency are included;
completion callbacks are deferred. Carry AC-12/13 into MVP architecture and testing.
The PRD proposes sample-data draft preview, registered tenant assets/styles and
transient source retries based on existing source terminology; these detailed
interpretations must not be mistaken for new confirmed policy. Resolve exact
retry budgets, idempotency scope/window and cancellation races without assuming
that feature inclusion approved the earlier defaults. Keep callback delivery
out of MVP; agree status/result retrieval through the queue integration contract.


## Data API reference and pagination scope — 2026-10-19

Use [api_swagger.json](../../../../.specs/api_swagger.json), OpenAPI 3.0.1,
operation QueryModelData: POST /api/{name}/query. User direction supersedes the
previous paginated-source MVP requirement: automatic page retrieval is deferred.
Keep multiple-source orchestration and report/PDF pagination.

Documented contract:
- Required x-account header: tenant or configuration identifier. Bind it to trusted
  tenant configuration; it is not by itself proof of authorization.
- application/json QueryRequest: nullable props and orderBy string arrays, filter
  object, and nullable int32 pageSize/pageNum. No required fields are listed.
- Optional templateForm query switch selects a template-form service; its named
  alternative body type is not referenced by the operation's request schema.
- Swagger HTTP 200 references Void; the user-supplied query_response_schema.json takes precedence for response parsing.

Reference gaps: the path's name parameter is not declared in the operation;
header/query parameter schemas are absent; JsonNode does not specify a practical
filter grammar. Response records are now resolved to result.items by the supplied schema. Paging
defaults, metadata semantics, error shapes and replay safety still need verification.
Use the supplied response schema; do not invent filter syntax, interpret no declared
security as an authorization guarantee, or assume omitted pageSize means unlimited.

MVP consumes one result per configured query without traversing pages. Validate
that representative business queries return the needed records before promising
complete documents; known truncation must not be hidden as success. Confirm source
retry safety separately because the operation uses POST. Architecture must retain
endpoint restrictions, cumulative resource bounds and tenant-safe mappings.

## Response parsing contract

Reference: [query_response_schema.json](../../../../.specs/query_response_schema.json),
JSON Schema draft-04. Require root result (object) and result.items (array),
count/currentPage/pageSize (integers), selectedProps (array), properties (object).
Map result.items into the source’s approved data target. Preserve metadata
separately, item order, case-sensitive field names, nulls and exact numeric values.
Reject missing or wrongly typed required envelope fields; an empty array is valid
structure, with business behavior governed by the empty-report policy.

The file uses an array of 100 positional item schemas and model-specific property
names. Do not infer a fixed array length: no minItems/maxItems is specified for
result.items. Do not silently rewrite the supplied schema or impose its model
fields on other models; record validation must use the relevant model contract.
selectedProps items are unconstrained in this schema; do not assume strings.
Metadata such as label, format, scale and precs is not executable configuration.

Count semantics, currentPage numbering and default limits are unspecified. Parsing
these fields neither proves completeness nor enables automatic pagination. Test
envelope errors, empty/multiple items, precision/null preservation and per-model
mapping. The source schema establishes no separate error-response envelope.

## Layout retrieval contract

User confirmed `/forms/{name}` as the layout endpoint. The local Swagger reference
defines GET (GetForm), a required string path parameter name, and required
x-account tenant/configuration header. It returns the stored definition as JSON
or text; HTTP 200 has no response schema or content declaration. Do not infer
the GET envelope from POST/PUT request wrappers or from query_response_schema.json.

Fetch through the registered origin and authorized form/account mapping. Validate
the decoded layout against the report template contract before rendering; fail
retrieval or validation explicitly rather than substituting an empty layout.
sample_form_layout.json now supplies an unwrapped layout object; confirm whether
the GET transport always returns this directly or can encode/wrap it. Publication, version pinning and retry behavior remain design questions;
the GET endpoint does not establish upstream immutable revisions. The upstream
POST/PUT/DELETE operations exist but are not required by layout retrieval.

## Concrete simple-list layout reference — 2026-10-21

Source: [sample_form_layout.json](../../../../.specs/sample_form_layout.json).
This is a layout example, not a JSON Schema or a complete form API response contract.

- Root: name customers-list, version 1.0.0, title Customers, mode list,
  description, one primary model and empty fields object.
- models[0]: alias customers, ref.type model, ref.name customers, ref.version 1.0.0.
- template: tag flex, id customersListForm, direction column, gap md.
- Its list child: id customersList, dataSource type model/name customers/version
  1.0.0, primaryKey customerId, displayModes table/compactList, default table.
- Columns map field keys to labels: firstName/First Name, lastName/Last Name,
  email/Email, customerType/Type, status/Status, city/City. City is hidden;
  status has variant status. All columns declare sortable true.
- Search is enabled over customerId, firstName, lastName, email and city.

Proposed static mapping (A-13): flex column supplies flow order, list supplies a
repeating table, columns supply labels/field bindings and visibility. Bind customer
records from the query response result.items. Do not output the primary key as a
column unless declared visible. Do not infer SQL/filter syntax, sort direction or
search criteria from UI capabilities. The sample’s model version has no documented
transport selector in POST /api/{name}/query; do not invent a version parameter.

The spec uses bands while this file uses a tag/props tree. Architecture must define
a supported conversion or shared representation, including title/description
placement, named gap scale, status presentation and pagination rules. Static
exports should not silently ignore unsupported content; distinguish presentation
metadata from required renderable nodes. This sample contains no explicit report/
page header/footer bands, totals, grouping or export projections, and therefore
does not settle the Sales Order layout contract or feature support generally.

No fixed pixel/point dimensions or colors can be inferred from gap md or variant
status. Missing-field handling remains the agreed data policy; do not fabricate
values. Query response schema rows describe a different model, so its positional
record definitions must not become a universal customer-row validator.
