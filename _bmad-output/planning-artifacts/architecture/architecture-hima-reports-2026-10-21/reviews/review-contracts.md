# Contract adversary review

Verdict: changes needed before the shared contracts are frozen. The explicit implementation gates appropriately avoid claiming production evidence; the findings below concern incompatible interpretations within the proposed architecture, not missing proof of a chosen library or deployment.

## High — Preview has no admissible submission representation

Evidence: AD-3 and the SubmitReport/v1 row (lines 64, 168) enumerate only clientRequestId, idempotencyKey, reportKey, parameters, format and mode. AD-6 requires published local revisions for jobs but allows private draft preview; AD-14 (150) requires an isolated draft layout and explicit sample SourceResults.

Two compliant modules: ingress accepts only the enumerated request fields and resolves reportKey to a published definition; the preview executor requires a draft snapshot and sample datasets. No defined field, resource or lookup supplies those inputs. Passing samples through business parameters would invent a second contract and change hash/validation semantics.

Fix: define a discriminated render/preview submission schema, or a tenant-owned immutable PreviewDefinition resource referenced by reportKey. Specify draft/sample ingestion, ownership, hash inputs and completeness-validation exceptions. Retain the common job pipeline and explicitly exempt preview from published-definition/live-source requirements.

## High — Retry/recovery behavior has no state transition contract

Evidence: AD-4 (72) defines running → uploading → completed and processing failures → failed, declares failed terminal, and mentions retry scheduling. AD-5 permits three worker attempts.

Two compliant modules: repository accepts only listed transitions and marks a transient worker failure failed; coordinator schedules another claim expecting queued eligibility. Alternatively one coordinator holds running throughout backoff while another queues jobs again. Cancellation, claim queries and monitoring then disagree despite observing the stated fencing rules.

Fix: specify job versus attempt state, retry eligibility and exhaustion, backoff persistence, claim predicate, recovery from uploading, and whether retries retain running or transition back to queued. Define cancellation during backoff. Failed must mean retry budget exhausted or nonretryable failure, if that is intended.

## High — Output adoption and orphan sweeping can race

Evidence: AD-12 (136) permits crash recovery either to adopt a verified attempt or delete and retry, and permits sweeping private/orphan files. It requires verification before DB completion but supplies no ownership protocol shared with the sweeper.

Two compliant modules: recovery verifies an unreferenced output and prepares fenced adoption; cleanup sees no published output row and deletes it before recovery commits. Completion now points to a missing file. Lease fencing of job writes does not fence filesystem deletion.

Fix: define persisted upload-intent states and a shared transactional claim/CAS for adopt versus delete. An adoptable or leased intent cannot be swept; a deletion-claimed intent cannot be published. Recovery verifies after claiming, publishes transactionally, and cleanup performs idempotent deletion only after the claim. Include a deterministic interleaving fixture.

## Medium — Correlation identity and idempotency identity are underspecified together

Evidence: AD-3 correlates receipts/jobs by clientRequestId; AD-5 scopes deduplication by tenant/caller/operation/idempotencyKey and hashes canonical request fields (78); receipt lookup uses clientRequestId (178). The operation discriminator, receipt uniqueness and correlation-field hash treatment are undefined.

Two compliant modules: HTTP adapter identifies operation by endpoint while queue adapter identifies it by mode; the same logical request becomes two jobs. Another pair treats a changed clientRequestId as either transport-only metadata or hash-significant content. Returning the original receipt also leaves lookup by a retry's new clientRequestId undefined. A reused clientRequestId with a new key is likewise ambiguous.

Fix: specify operation values independent of transport, exact canonical hash fields, clientRequestId uniqueness scope and reuse rules, and whether retry correlation aliases are accepted. Define atomic receipt/key/job insertion or association under concurrency, including rejected requests and expired tombstones.

## Medium — Snapshot serialization is named but lacks round-trip binding rules

Evidence: AD-8 requires lossless numeric decoding, AD-10 defines date/datetime/integer/decimal distinctions, AD-9 persists reusable SourceResults and the consistency table declares SourceResult/v1 rows as Value objects. Only decimal coefficient/scale serialization is mentioned; raw JSON does not carry date/datetime or integer-versus-decimal tags.

Two compliant modules: query adapter classifies a schema date string as date while snapshot reader restores text; evaluator then rejects a date expression after recovery although first execution passed. Numeric 1 versus 1.0 may similarly change type or canonical hash after persistence.

Fix: freeze tagged Value wire encoding, SourceResult canonicalization/hash rules, item-contract-driven conversions, and null/missing behavior for snapshots and preview samples. Add round-trip fixtures proving evaluator-visible equality before/after persistence. G2/G4 may own the fixture gate, but should explicitly include this cross-module contract.

## Not findings

- Deferred vendor selection, unknown upstream count semantics, and production performance evidence are explicitly gated and are not presented as solved.
- Tenant-scoped access, publication after fenced completion, immutable attempt keys and source completeness refusal are useful constraints already present; no wholesale replacement is warranted.
- Line references are to the draft read for this review and may move after editing.

## Resolution recheck

Verdict: **PASS for the five findings above.** Rechecked the revised spine without broadening scope.

- Preview: AD-3/14 now define the discriminated request and immutable PreviewDefinition with sample normalization, retention and authorization; AD-6 publication requirement is restricted to render jobs.
- Retry lifecycle: AD-4 now separates attempt state, defines fenced requeue/backoff/resume, claim eligibility, cancellation and terminal failure conditions.
- Filesystem race: AD-12 now shares upload-intent ownership between adoption and cleanup, serializes claims, and forbids publication after deletion claims.
- Correlation/idempotency: AD-5 now fixes the operation and canonical hash fields, correlation uniqueness/aliases, conflict rules and transactional ownership.
- Snapshot codec: AD-8/10 now bind schema-directed conversion, tagged values, canonical hashing and shared round-trip fixtures.

No remaining concrete high/medium inconsistency from these findings. This is document-contract acceptance, not implementation or runtime verification; the declared gates still apply.
