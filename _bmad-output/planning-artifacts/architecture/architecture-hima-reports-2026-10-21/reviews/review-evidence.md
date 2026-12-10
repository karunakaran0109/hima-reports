# Evidence and source reconciliation review

Verdict: targeted correction needed; named versions and supplied API/layout interpretations are supported. Reviewed on 2026-10-21. No source files or spine edited.

## Findings

### E1 — High: shared egress enforcement is missing from the implementation contract

AD-6 allows a registered origin and encoded form name; AD-8 mentions a configured endpoint. Neither defines the enforcement owner for destination IP validation at connection time, method/path allowlists, redirect rejection/revalidation, or connection and response-size limits. This weakens the unsuperseded source spec §13/§21 and AC-15 while the map still claims AC-15 coverage. An origin allowlist alone does not prevent DNS rebinding or default HTTP-client redirect behavior. Add a shared egress transport/policy owner used by both FormSource and DataSource, rejecting redirects by default, enforcing registered destination/method/path/account policy and limits, and testing destination changes at dial/redirect boundaries. Keep explicitly approved private service networks distinct from blanket allowance of loopback/link-local/metadata addresses. This is an inherited requirement, not a new product scope proposal.

### E2 — Low: derived response-schema profile should be explicit

AD-8 correctly recognizes the 100 positional item schemas as model-specific, but the same qualification is not made for `result.properties`. The supplied schema requires 17 model-specific metadata keys and nested descriptors (including `precs` spelling), whereas the spine only requires an object. That generalization is reasonable for customer records but is a derived envelope profile, not validation against the complete supplied schema. Name/version the derived envelope profile and state that row and properties descriptors use per-model contracts; preserve the original fixture and validate its full schema in its own fixture test. This avoids later implementers disagreeing over whether missing AccountID metadata must fail every report.

## Verified without findings

- The official [Go release feed](https://go.dev/dl/?mode=json) currently reports go1.27.3 stable, and [PostgreSQL supported versions](https://www.postgresql.org/support/versioning/) lists 18.6 as current supported minor. The document accurately labels them seed pins, not tested deployment dependencies.
- [PostgreSQL SELECT documentation](https://www.postgresql.org/docs/18/sql-select.html) explicitly permits SKIP LOCKED as useful for queue-like tables while warning of inconsistent views. Durable queue reliability is correctly presented as application architecture, not a built-in vendor guarantee.
- [Go module layout guidance](https://go.dev/doc/modules/layout) supports cmd/internal for server projects. [UseNumber](https://pkg.go.dev/encoding/json#Decoder.UseNumber) avoids default float64 conversion; exact decimal conversion/validation remains an application obligation. [encoding/csv](https://pkg.go.dev/encoding/csv) supplies CSV IO, not spreadsheet formula sanitization, which the spine adds separately.
- No PDF/XLSX renderer or unverified library capability is asserted as selected; G5 deliberately defers selection and proof.
- Swagger verifies GET /forms/{name}, POST /api/{name}/query, required x-account, and QueryRequest props/filter/orderBy/pageSize/pageNum. QueryRequest disallows additional properties; the shared generated request contract should preserve that. The optional templateForm query parameter is not required for current scope.
- The query response requires result.items and integer count/currentPage/pageSize plus array selectedProps and object properties. No schema statement proves count semantics, minimum item count, a 100-row cap, or pagination completeness. The spine correctly avoids these inferences.
- The layout fixture indeed has ordered firstName/lastName/email/customerType/status visible columns; city is hidden, customerId is primaryKey, list title/description are supplied, and table is default. Static interpretation, md spacing, and status behavior are correctly marked assumptions.
- Latest decisions supersede automatic API pagination and storage scope; these were not counted as discrepancies. Local publication ownership, source replay attestation and metadata semantics are already clearly gated, not falsely claimed as supplied API facts.

## Resolution recheck — 2026-10-21

Pass for the two prior findings; no remaining evidence-review findings.

- E1 resolved by AD-16: shared upstream policy owns endpoint/method/path limits, validates connection-time addresses and TLS hostname, rejects redirects across forms and query adapters, and defines negative AC-15 fixtures. Private service allowances remain explicitly bounded.
- E2 resolved by AD-8 and the canonical contract table: QueryResultEnvelope/v1 is explicitly derived, retains required envelope fields/types, and uses versioned model-specific metadata contracts rather than universally applying sample names.

Scope of this recheck was prior issues only. Version evidence was not re-fetched; the earlier verified results stand. No implementation tests or production security validation are claimed.
