# Architecture rubric and PRD reconciliation review

Verdict: strong planning spine, with three contract gaps to close before dependent implementation. It correctly remains a draft; no approval or implementation evidence is inferred.

## Findings

### High — Preview cannot be expressed by the central submission contract

AD-3 and the consistency table restrict SubmitReport/v1 to clientRequestId, idempotencyKey, reportKey, parameters, format and mode. reportKey resolves a published definition, whereas AD-14 requires an isolated draft and explicit sample SourceResults. No draft revision/sample snapshot reference or separate preview input contract connects those requirements. Two adapters could invent incompatible preview payloads and idempotency hashes. FR-15 and PA-04 make preview an MVP capability.

Fix: define a discriminated render/preview request, or a separate versioned preview contract. Specify tenant-owned immutable draft/sample references, sample validation, permissions, and their inclusion in the request hash; forbid live fetch on the preview branch. Freeze this at G2 before preview stories merge.

### High — Acquisition resource containment is not assigned to a bounded process

AD-15 puts worker subprocesses under hard memory/CPU/time limits and leaves the coordinator outside them. The structural seed shows the coordinator calling the query API, while AD-8/9 require lossless decode, validation, concurrent acquisition and persistence of snapshots. The document does not assign those operations to the limited subprocess or require bounded streaming in the coordinator. Multiple legal-sized responses can therefore exhaust the shared process despite the render worker limit, violating NFR-4/AC-16 and tenant isolation of failures.

Fix: put source acquisition/decoding/normalization inside the per-job isolation envelope, or specify streaming/spooling and aggregate coordinator memory reservations with enforced limits. Explicitly cover decompressed bytes, parse allocation and concurrent jobs, not only response-byte counters. Include this in G6 failure fixtures.

### Medium — Safe egress lacks an enforceable network destination rule

AD-6 registers an origin and allowlists the form path segment; AD-8 uses endpointId and trusted account mapping. These constrain user input but do not define redirect, DNS/rebinding or proxy behavior for adapters. FR-14/NFR-1 and the addendum explicitly require SSRF and redirect validation. An adapter can follow a redirect outside the registered origin, forwarding account context or accessing an unapproved destination while claiming conformance.

Fix: add a common egress policy owned by the HTTP adapter boundary: approved schemes/hosts/ports and private-network destinations, redirect rejection or per-hop revalidation without cross-origin context forwarding, and approved DNS/IP resolution behavior. Gate deployment on negative fixtures at G1/G3. Do not indiscriminately prohibit private IPs: upstreams are intentionally private.

## Rubric assessment

| Dimension | Assessment |
| --- | --- |
| Decisions enforceable | Pass with the preview/egress gaps above. Named ports, state owner, fencing, canonical values and definition ownership constrain independent implementations. |
| Rules prevent stated divergence | Strong. Input normalization and separate PDF/tabular projections prevent renderer-specific query/value rules. Request versioning needs the preview completion above. |
| Operational coverage | Strong state/recovery/storage/expiry coverage; acquisition isolation needs clarification. Single-host limitation is explicit rather than hidden. |
| Security coverage | Trusted context, tenant-scoped relations, private artifacts and authorization are clear. Egress mechanics need a shared rule. |
| Data coverage | Strong. Envelope versus model validation, lossless values, completeness uncertainty and no automatic pagination are preserved. |
| Rendering coverage | Strong boundaries and gate placement; actual schemas, Sales Order fixture, algorithms and vendors intentionally await G2/G5. |
| Deferred decisions | Owners are role-based, not named people; prerequisites and evidence are explicit. The shared-contract-before-dependent-merge rule prevents arbitrary choices. Keep draft status until ratified. |
| Source scope | Latest user decisions and optional boundaries are preserved. No material silent expansion found; local publication, queue provider and policies are correctly labeled assumptions. |

## PRD and addendum reconciliation

- FR-1/2/7/8: GET forms, both layout profiles, immutable local revisions, Sales Order and list fixture requirements are represented. G2 explicitly carries unresolved lifecycle and full Sales Order schema questions.
- FR-3/10: POST query, x-account binding, result.items, separate required metadata, model-specific validation, dependent sources and pagination deferral match. G3 appropriately blocks unproven completeness/replay claims.
- FR-4/9: all three formats, explicit projections, exact values and bounded expressions are covered; proposed rounding/null/language behavior remains gated.
- FR-5/13: local-file MVP, configurable root, future adapters, 24-hour default and separate availability are covered. API-only custody is an assumption requiring G1; it is not falsely attributed to the user.
- FR-6/11/12: queue-first submission, sync continuation, status discovery, durable acceptance, fencing and bounded recovery are covered. Database queue and polling are explicit proposals for OQ-2.
- FR-14: identity propagation and tenant ownership covered; egress finding above completes the addendum's redirect/SSRF expectations.
- FR-15: all five selected features remain in scope, callbacks deferred. Preview behavior is described but its interface is incomplete as noted above.
- NFR-1–7: addressed through rules and gates. NFR-5's horizontally scalable worker expectation is intentionally narrowed to a single execution/storage host, with multi-host changes required. This is an explicit outstanding reconciliation, not an already satisfied scalability requirement; G6 ratification must resolve it before claiming full PRD conformance.
- Acceptance: AC-01–17 and PA-01–08 have coverage in rules or capability mapping. Evidence-dependent performance and deterministic output are correctly not claimed as demonstrated.
- Technical addendum: numeric profiles, immutable dependencies, leases/intents, decoder safety, rendering evaluation, future connectors and production evidence are retained. Detailed caps are deferred to pinned policy profiles and workloads rather than treated as proven capacities.

No source files or spine edits were made in this review.

## Resolution recheck

Verdict: PASS for the three findings above, based on the revised spine. This is document-level verification, not execution evidence or approval of proposed policies.

- Preview finding resolved: AD-3 defines discriminated reportKey/previewKey variants; AD-14 supplies immutable caller-owned PreviewDefinition creation, validated sample sets, reference lifetime and idempotency behavior.
- Acquisition isolation finding resolved: AD-15 places acquisition, decoding, normalization and rendering in the bounded subprocess; imports and preview decoding are similarly isolated. Coordinator messages are bounded references rather than source bodies. AD-16 additionally bounds decompressed data and allocations.
- Egress finding resolved: AD-16 owns shared destination/method/path rules, connection-time address validation and disabled redirects, with explicit negative fixtures.

No remaining findings from this recheck. The previously noted single-host/scaling reconciliation remains explicitly governed by G6 and does not change this bounded review verdict.
