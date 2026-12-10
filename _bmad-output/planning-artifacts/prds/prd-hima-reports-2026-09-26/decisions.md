# Requirements decisions

## 2026-10-19 — Query API and pagination

- User selected `.specs/api_swagger.json` as API reference and `POST /api/{name}/query` for data retrieval.
- Automatic paginated API retrieval is deferred for now, superseding the prior MVP inclusion. Multiple sources and PDF pagination remain in scope.
- Updated FR-3/FR-10, PA-07, OQ-4, A-3, MVP boundaries and architecture notes.
- Required `x-account` and QueryRequest fields were verified in the local reference. The response schema, filter grammar and completeness behavior remain unverified.
- `.specs/SPEC.md` and `.specs/api_swagger.json` were not changed.
- Work proceeds directly with repository files and standard tools, without BMAD/BMOD workflows.

## 2026-10-19 — Response schema supplied

- User directs response parsing to .specs/query_response_schema.json, overriding Swagger Void.
- Records are result.items; required metadata is count, currentPage, pageSize, selectedProps and properties.
- Updated parsing requirements and PA-07. Model-specific positional schemas are not generalized or changed; metadata meanings and per-model mappings remain open.
- Automatic pagination remains deferred. Source files are unchanged; no runtime parser implementation is claimed.

## 2026-10-19 — Layout endpoint

- User selected /forms/{name} for layout retrieval; Swagger verifies GET, operation GetForm, with required name and x-account.
- Updated FR-1, UJ-1, FR-7, PA-01 and OQ-3, plus architecture notes.
- GET payload structure and template lifecycle/version ownership remain open; do not reuse the data envelope or infer authorization to mutate forms.
- Source spec and API reference remain unchanged.

## 2026-10-21 — Simple list layout reference

- User supplied .specs/sample_form_layout.json as a simple-list report layout.
- Captured customers-list flex/list structure, model binding, column order and visibility in UJ-2, FR-1, PA-08 and the architecture notes.
- Static output interpretation is A-13; compatibility with the bands format and upstream version/transport guarantees remain explicit open items.
- Source files are unchanged; this is a requirements update, not a runtime renderer implementation.
