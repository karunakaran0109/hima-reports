# Architecture context handoff — 2026-10-21

## Current task and authority

User requests context compaction and bmad-architecture. This explicit request authorizes this architecture workflow despite the earlier general preference against BMAD/BMOD. Previous Fast-path preference remains relevant; new decisions must be marked assumptions, not approvals. Latest user decisions override earlier drafts. PRD is draft, not finalized. Keep .specs/SPEC.md and supplied JSON references unchanged.

## Inputs

- .specs/SPEC.md — original detailed baseline; known discrepancies below.
- .specs/api_swagger.json — API reference.
- .specs/query_response_schema.json — response envelope takes precedence over Swagger Void.
- .specs/sample_form_layout.json — concrete simple-list input, not a universal schema.
- _bmad-output/planning-artifacts/prds/prd-hima-reports-2026-09-26/prd.md — current working requirements, FR-1–FR-15, AC-01–AC-17, PA-01–PA-08, A-1–A-13.
- Same PRD folder: addendum.md and decisions.md — technical context and latest changes.
- Historical reviews/forge outputs are rationale, not evidence of approved policies or passing tests.

## Confirmed direction

Go multi-tenant reporting engine for own internal applications. JSON layouts and API data. PDF/XLSX/CSV; Sales Order confirmation uses PDF with customer/order header, line table, total and repeated table headers across PDF pages. Multiple independent/dependent sources. Local-file storage in MVP; SFTP/S3/other storage deferred but extensible. Application queue submission starts simple; additional queue providers later. Sync support remains inherited, not explicitly removed. Preview, branding, cancellation, retries and client idempotency included; completion callbacks deferred. Database connectors (PostgreSQL/MySQL/others) are future extensions. Built-in fonts, private unauthenticated upstream REST and configurable 24-hour output retention are inherited confirmed constraints.

## API and parsing contracts

Layout: GET /forms/{name}, GetForm, required name and x-account. Swagger says JSON or text without GET response schema. Sample gives unwrapped layout object but does not prove all transport encodings.
Data: POST /api/{name}/query, QueryModelData, required x-account. QueryRequest fields: props, filter, orderBy, pageSize, pageNum. Resolve account/model via authorized configuration. Filter grammar and replay guarantees not established.
Response: result.items are records; required result metadata count/currentPage/pageSize (integers), selectedProps (array), properties (object). Schema draft-04 has 100 positional model-specific item schemas; not a required 100-row length or universal business-row schema. Preserve row order, nulls, case and numeric precision. Count semantics/default query limits remain unknown.
Automatic API pagination is deferred by latest direction, superseding earlier inclusion. Do not auto-fetch pages or assume omitted pageSize means all records. PDF pagination is still required.

## Concrete list layout

customers-list version 1.0.0, mode list, primary customers model/version 1.0.0. Template flex column/gap md contains list with model dataSource, primaryKey customerId, default table and alternate compactList. Columns firstName,lastName,email,customerType,status visible; city hidden. Search/sort are UI capability metadata, not chosen filters/order. Proposed static mapping uses five visible columns in declared order, no added primary-key column. Named gap/status styling require mapping. Version strings do not prove immutable retrieval. Sample lacks explicit bands, totals, groups and export projections.

## Open architecture-impacting decisions

- flex/list input versus spec bands: compatible normalization and supported contract.
- External form lifecycle, version pinning/snapshots and template management ownership.
- Queue producer boundary, message schema, durable identity and completion/result retrieval.
- Local-file deployment/custody/access/expiry versus stateless workers and horizontal scaling.
- Tenant/caller authorization; x-account is not authentication evidence.
- Exact numeric/null/grouping/empty-output/language rules remain proposed.
- Retry budgets, idempotency windows, cancellation race rules remain proposed.
- Query completeness/snapshot behavior and per-model mappings remain unverified.
- Infrastructure, persistence, libraries and resource/performance targets not selected or measured.

## Progress and next action

Architecture skill and configuration read; no existing spine or Go implementation found in scan. Output folder is this folder. Before architecture drafting, confirm whether only the implementation decision document is needed or also an additional human-facing artifact, and its audience/purpose. Carry forward Fast path, offering Coaching as an alternative. Do not claim model context was mechanically compacted: this file is a persistent concise handoff. Then initialize architecture memory, investigate sources, research any newly bound technologies, draft and validate the spine. Do not mark unresolved architecture or the PRD final.
