# SPEC.md requirements review

Date: 2026-09-23

Scope: requirements review of SPEC.md; no implementation or third-party dependency verification. SPEC.md was not modified.

The document establishes a clear product direction but leaves behavior contracts and scope decisions unresolved. Findings describe specification gaps and their possible consequences, not verified implementation defects.

Independent lenses: adversarial, edge-case hunter, and editorial structure. Overlap is retained: arithmetic, dependency immutability, source pagination, mapping collisions, synchronous overflow, cancellation, and expiry were independently identified.

## adversarial

### Finding 1

**Location:** SPEC.md §5 Tenant isolation; §13 Data sources

**Trigger condition:** A tenant-scoped endpoint points to a shared unauthenticated upstream API whose paths or query parameters can select another tenant’s records.

**Guard snippet:** Each registered endpoint must bind to an administratively enforced upstream tenant boundary. Tenant-selecting path/query values must derive from trusted configuration and cannot be overridden by parameters or expressions.

**Potential consequence:** Tenant-scoped registry lookups succeed while reports retrieve another tenant’s business data.

### Finding 2

**Location:** SPEC.md §16 Public API outline; §19 Security

**Trigger condition:** Trusted tenant context identifies the tenant but supplies no caller permissions for administrative endpoint registration, template publication, cancellation, or document download.

**Guard snippet:** Specify trusted caller identity and permission claims, administrative versus execution permissions, and enforcement for every API operation.

**Potential consequence:** Any caller within a tenant can change approved destinations, publish templates, or access other users’ reports without an explicit authorization policy.

### Finding 3

**Location:** SPEC.md §7.1 Parameters; §12 Expressions

**Trigger condition:** Invoice calculations use decimal parameters and JSON numeric values without defined precision, scale, rounding, or division semantics.

**Guard snippet:** Define exact decimal representation across parsing, expressions, aggregation, formatting, and exports; specify rounding mode, rounding stage, overflow, and divide-by-zero behavior.

**Potential consequence:** Totals differ across renderers or accumulate rounding errors in financial documents.

### Finding 4

**Location:** SPEC.md §13.1 Dependency execution

**Trigger condition:** Concurrent sources write identical or overlapping context targets, such as data.invoice and data.invoice.lines.

**Guard snippet:** Reject duplicate and ancestor/descendant mapping targets unless an explicit, deterministic merge rule and execution ordering are declared.

**Potential consequence:** Concurrent writes overwrite results or produce nondeterministic report data.

### Finding 5

**Location:** SPEC.md §13 Data sources

**Trigger condition:** An upstream collection spans multiple REST pages, but the template and orchestration contracts specify no pagination mechanism.

**Guard snippet:** Either explicitly limit MVP sources to single-response datasets and detect incompleteness, or define pagination tokens, termination, ordering, aggregate limits, and retry behavior.

**Potential consequence:** Reports silently omit records while still showing successful completion and apparently valid totals.

### Finding 6

**Location:** SPEC.md §3.1 Must have; §8 Band and layout model; §14 Pagination and rendering

**Trigger condition:** A template groups data without specified group keys, sorting requirements, nesting rules, aggregate scopes, or empty-group behavior.

**Guard snippet:** Define group declarations, stable ordering, nested-group support, aggregate evaluation scope, and header/footer behavior across page boundaries.

**Potential consequence:** Different implementations produce inconsistent grouping and subtotals from the same template and data.

### Finding 7

**Location:** SPEC.md §6 Template lifecycle; §11 Fonts and styling

**Trigger condition:** A published version references an asset or tenant default that changes after publication.

**Guard snippet:** Pin or snapshot all render-affecting dependencies, including asset contents, resolved tenant styles, fonts, locale configuration, and reusable fragments, with hashes recorded for execution.

**Potential consequence:** Immutable template versions generate different documents despite unchanged template JSON and source data.

### Finding 8

**Location:** SPEC.md §15 Job processing

**Trigger condition:** Completed outputs reach retention expiry even though completed is also declared terminal.

**Guard snippet:** Define execution completion separately from output availability, or explicitly permit completed -> expired and specify its API, download, and idempotency behavior.

**Potential consequence:** Implementations disagree about legal state transitions and whether expired jobs can return or regenerate results.

### Finding 9

**Location:** SPEC.md §15 Job processing; §21 Observability and reliability

**Trigger condition:** Cancellation arrives during upload, or races with the transition to completed.

**Guard snippet:** Specify which states accept cancellation, the atomic winner between cancellation and completion, cleanup of uploaded artifacts, and responses to late cancellation.

**Potential consequence:** A cancelled job leaves a downloadable output, leaks storage, or reports inconsistent terminal outcomes.

### Finding 10

**Location:** SPEC.md §15 Job processing

**Trigger condition:** A synchronous render exceeds its thresholds after data acquisition or the client disconnects during processing.

**Guard snippet:** Require a persisted execution identity and define threshold-exceeded behavior, timeout responses, disconnect handling, and whether work continues asynchronously under the same identity.

**Potential consequence:** Clients cannot discover completed work and retries create duplicate executions or orphaned outputs.

### Finding 11

**Location:** SPEC.md §14 Pagination and rendering

**Trigger condition:** A template contains multiple detail collections, nested tables, or mixed headers and data, but XLSX conversion has only broad band-mapping guidance.

**Guard snippet:** Define explicit worksheet projections, column schemas, collection selection, type preservation, unsupported-element handling, and multi-table behavior.

**Potential consequence:** Valid templates produce ambiguous spreadsheets or lose business data through renderer-specific choices.

### Finding 12

**Location:** SPEC.md §19 Security; §20 Suggested initial limits

**Trigger condition:** A small valid input expands into a large parsed JSON tree, repeated layout structure, or decoded image set before byte, row, or output limits are reached.

**Guard snippet:** Set a mandatory per-job memory budget, bounded intermediate node counts and aggregate decoded-image limits, with enforcement throughout acquisition, evaluation, layout, and rendering.

**Potential consequence:** One report exhausts a worker and interrupts unrelated tenants’ jobs despite satisfying listed input and output limits.

### Finding 13

**Location:** SPEC.md §12 Expressions; §13 Data sources

**Trigger condition:** Required source fields are missing, null, mistyped, or selected as an unexpected collection/object shape.

**Guard snippet:** Define source result contracts and missing/null/type-error semantics for selectors, field access, arithmetic, conditional visibility, and totals; fail required-data violations explicitly.

**Potential consequence:** An upstream schema change produces blank or incorrect documents that are nevertheless marked successful.

## edge-case-hunter

### Finding 1

**Location:** SPEC.md:232-233

**Trigger condition:** A parameter is omitted, explicitly null, unknown, or outside its numeric range.

**Guard snippet:** Define required/default/nullability rules, unknown-parameter handling, and numeric bounds for each parameter.

**Potential consequence:** Equivalent requests validate differently or reach rendering with unusable values.

### Finding 2

**Location:** SPEC.md:337-343

**Trigger condition:** Financial totals require decimal arithmetic, rounding, empty aggregates, or division by zero.

**Guard snippet:** Specify decimal precision, rounding mode, empty-aggregate results, null propagation, and arithmetic error behavior.

**Potential consequence:** Invoices contain inconsistent monetary totals across templates or formats.

### Finding 3

**Location:** SPEC.md:181-187

**Trigger condition:** A published template's referenced asset or reusable fragment changes or disappears.

**Guard snippet:** Pin immutable dependency versions at publication and retain them while published versions reference them.

**Potential consequence:** An unchanged published template produces changed output or stops rendering.

### Finding 4

**Location:** SPEC.md:254-255,390-393

**Trigger condition:** Concurrent sources write the same target or overlapping parent and child targets.

**Guard snippet:** Reject overlapping source targets or require an explicit deterministic merge policy.

**Potential consequence:** Source completion order changes report data or causes concurrent context mutation.

### Finding 5

**Location:** SPEC.md:375-386

**Trigger condition:** A same-host redirect changes port, scheme, path, or HTTP method.

**Guard snippet:** Revalidate origin, destination address, method, and path policy on every redirect; cap redirect count.

**Potential consequence:** A registered query endpoint redirects into an otherwise forbidden service or route.

### Finding 6

**Location:** SPEC.md:375-386

**Trigger condition:** An upstream returns paginated JSON containing only the first portion of report data.

**Guard snippet:** Declare source pagination unsupported or define bounded continuation, termination, and cumulative limits.

**Potential consequence:** Reports silently omit later rows and calculate incomplete totals.

### Finding 7

**Location:** SPEC.md:390-393

**Trigger condition:** A source fails after sibling sources succeed while downstream dependencies remain blocked.

**Guard snippet:** Define fail-fast versus optional-source semantics, sibling cancellation, downstream skipping, and final job outcome.

**Potential consequence:** Jobs hang or render partially populated documents without a defined contract.

### Finding 8

**Location:** SPEC.md:423-429

**Trigger condition:** Repeated headers consume available page height or pagination constraints cannot jointly be satisfied.

**Guard snippet:** Require positive body space and pagination progress; define constraint precedence and explicit failure.

**Potential consequence:** Pagination repeatedly creates empty pages or produces inconsistent row placement.

### Finding 9

**Location:** SPEC.md:436-444

**Trigger condition:** The selected collection is empty, null, missing, or not a collection.

**Guard snippet:** Specify empty-output behavior separately from missing-data and type errors for every export.

**Potential consequence:** Clients receive inconsistent blank files, headers, or failures for the same report.

### Finding 10

**Location:** SPEC.md:436-439,582-583

**Trigger condition:** Configured report limits permit workbook content exceeding worksheet, column, or cell capacity.

**Guard snippet:** Enforce format-specific hard limits and define sheet splitting versus explicit rejection.

**Potential consequence:** XLSX output truncates data or fails despite satisfying configured report limits.

### Finding 11

**Location:** SPEC.md:448-450

**Trigger condition:** A synchronous report exceeds routing thresholds only after fetching or rendering begins.

**Guard snippet:** Define threshold-crossing behavior: explicit failure or durable asynchronous continuation with a returned job identifier.

**Potential consequence:** Requests time out ambiguously and clients retry expensive work.

### Finding 12

**Location:** SPEC.md:455-463

**Trigger condition:** A completed output reaches its expiry time.

**Guard snippet:** Allow completed -> expired explicitly; distinguish execution terminality from output availability.

**Potential consequence:** Guarded transitions reject expiry because completed is also declared terminal.

### Finding 13

**Location:** SPEC.md:455-470

**Trigger condition:** Cancellation arrives during upload, or a worker dies after accepting cancellation.

**Guard snippet:** Define uploading cancellation outcomes and reconcile stale cancel_requested jobs into a terminal state.

**Potential consequence:** Cancellation remains pending indefinitely or completed output appears after cancellation acknowledgement.

### Finding 14

**Location:** SPEC.md:469-470,599-601

**Trigger condition:** A worker dies during upload or after object upload but before database completion.

**Guard snippet:** Reconcile stale uploading jobs; recover verified objects or delete orphaned and partial uploads.

**Potential consequence:** Jobs remain uploading indefinitely and untracked objects escape retention cleanup.

### Finding 15

**Location:** SPEC.md:465-467

**Trigger condition:** An idempotency key is reused after output expiry or execution metadata deletion.

**Guard snippet:** Specify key retention, expired-result responses, and when reuse permits a new execution.

**Potential consequence:** Retries permanently return unavailable output or unexpectedly generate a second report.

### Finding 16

**Location:** SPEC.md:599-601,637

**Trigger condition:** Output retention expires while physical cleanup is delayed.

**Guard snippet:** Enforce expiry on every download authorization independently of object deletion and cleanup progress.

**Potential consequence:** Expired reports remain downloadable beyond tenant retention.

### Finding 17

**Location:** SPEC.md:556

**Trigger condition:** A declared XLSX formula references external resources or incorporates untrusted source strings.

**Guard snippet:** Define an allowed formula grammar and prohibit external references and untrusted formula interpolation.

**Potential consequence:** Opening generated workbooks can trigger unintended external access or formula execution.

## structure

### Finding 1

**Pass:** structure

**Original text:** §24 Review items — 209 words

**Revised text:** MOVE immediately after §3 Scope. Group the existing items under product boundaries, infrastructure, rendering dependencies, and operational policies.

**Changes:** The decisions required before implementation planning appear after extensive implementation detail. Moving them forward makes the draft’s unresolved status actionable. Word impact: 0.

### Finding 2

**Pass:** structure

**Original text:** §23 Acceptance criteria — 210 words

**Revised text:** MOVE after the relocated review items and before §4 Architecture.

**Changes:** Readers should encounter the definition of success before the proposed implementation. Keep the qualification that performance targets require validation. Word impact: 0.

### Finding 3

**Pass:** structure

**Original text:** §16 Public API outline — 101 words; especially “Client authentication is outside the MVP…”

**Revised text:** MOVE the client-authentication paragraph into §5 Tenant isolation, alongside the trusted tenant-context requirement.

**Changes:** A foundational deployment boundary is buried beneath an endpoint table. Consolidating it with tenant-context rules makes the requirement easier to find and interpret. Word impact: 0.

### Finding 4

**Pass:** structure

**Original text:** §3.2 Should have — 63 words; related details in §§4.1, 13.2, 15, and 21

**Revised text:** QUESTION: Should detailed descriptions explicitly retain their §3 priority labels or link to the corresponding scope entry?

**Changes:** Cancellation, idempotency, retries, and distributed tracing appear as optional scope items but later read as unconditional responsibilities. Carry the existing priority into the detailed sections without changing the underlying decisions. Word impact: undetermined until wording is chosen.

### Finding 5

**Pass:** structure

**Original text:** §§7–14 — template model, layout, elements, HTML, fonts, expressions, sources, and rendering; 1,321 words including subsections

**Revised text:** MOVE under a shared “Template and rendering contract” parent heading, retaining the current content and relative sequence.

**Changes:** Eight peer sections fragment one conceptual area. A shared parent gives human readers a navigable hierarchy without removing detail. Word impact: approximately +5 heading words; body unchanged.

### Finding 6

**Pass:** structure

**Original text:** §4 Architecture and subsections — 200 words; JSON examples in §§7, 7.2, and 13

**Revised text:** PRESERVE the architecture diagram and concrete JSON examples.

**Changes:** These provide useful scaffolding between the product requirements and detailed implementation rules. They are not redundant summaries and should survive any shortening pass. Word impact: 0.
