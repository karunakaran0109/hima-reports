# Review finding coverage

Target: [.specs/SPEC.md](../../../.specs/SPEC.md). Input: [2026-09-23 review](../../reviews/spec-review-2026-09-23.md).

All 36 observations have a disposition. This maps draft requirements, not implemented or passing tests. Proposed profiles remain subject to §24 validation. Editorial moves were adapted to navigation links to preserve section references.

| Finding | Lens | Observation | Spec | Acceptance | Disposition |
|---|---|---|---|---|---|
| 1 | adversarial | A tenant-scoped endpoint points to a shared unauthenticated upstream API whose paths or query parameters can select another tenant’s records. | §5 | AC-01 | Addressed in draft |
| 2 | adversarial | Trusted tenant context identifies the tenant but supplies no caller permissions for administrative endpoint registration, template publication, cancellation, or document download. | §5, §16 | AC-01 | Addressed in draft |
| 3 | adversarial | Invoice calculations use decimal parameters and JSON numeric values without defined precision, scale, rounding, or division semantics. | §12.1 | AC-02 | Addressed in draft |
| 4 | adversarial | Concurrent sources write identical or overlapping context targets, such as data.invoice and data.invoice.lines. | §13.1 | AC-04 | Addressed in draft |
| 5 | adversarial | An upstream collection spans multiple REST pages, but the template and orchestration contracts specify no pagination mechanism. | §13.4 | AC-05 | Addressed in draft |
| 6 | adversarial | A template groups data without specified group keys, sorting requirements, nesting rules, aggregate scopes, or empty-group behavior. | §8.1 | AC-07 | Addressed in draft |
| 7 | adversarial | A published version references an asset or tenant default that changes after publication. | §6, §12.2 | AC-06 | Addressed in draft |
| 8 | adversarial | Completed outputs reach retention expiry even though completed is also declared terminal. | §15, §15.3 | AC-14 | Addressed in draft |
| 9 | adversarial | Cancellation arrives during upload, or races with the transition to completed. | §15.1 | AC-12 | Addressed in draft |
| 10 | adversarial | A synchronous render exceeds its thresholds after data acquisition or the client disconnects during processing. | §15 | AC-10 | Addressed in draft |
| 11 | adversarial | A template contains multiple detail collections, nested tables, or mixed headers and data, but XLSX conversion has only broad band-mapping guidance. | §14.1 | AC-09 | Addressed in draft |
| 12 | adversarial | A small valid input expands into a large parsed JSON tree, repeated layout structure, or decoded image set before byte, row, or output limits are reached. | §19, §20 | AC-16 | Addressed in draft |
| 13 | adversarial | Required source fields are missing, null, mistyped, or selected as an unexpected collection/object shape. | §12.1, §13.1 | AC-05 | Addressed in draft |
| 14 | edge-case-hunter | A parameter is omitted, explicitly null, unknown, or outside its numeric range. | §7.1 | AC-03 | Addressed in draft |
| 15 | edge-case-hunter | Financial totals require decimal arithmetic, rounding, empty aggregates, or division by zero. | §12.1 | AC-02 | Addressed in draft |
| 16 | edge-case-hunter | A published template's referenced asset or reusable fragment changes or disappears. | §6 | AC-06 | Addressed in draft |
| 17 | edge-case-hunter | Concurrent sources write the same target or overlapping parent and child targets. | §13.1 | AC-04 | Addressed in draft |
| 18 | edge-case-hunter | A same-host redirect changes port, scheme, path, or HTTP method. | §13 step 8 | AC-15 | Addressed in draft |
| 19 | edge-case-hunter | An upstream returns paginated JSON containing only the first portion of report data. | §13.4 | AC-05 | Addressed in draft |
| 20 | edge-case-hunter | A source fails after sibling sources succeed while downstream dependencies remain blocked. | §13.1 | AC-04 | Addressed in draft |
| 21 | edge-case-hunter | Repeated headers consume available page height or pagination constraints cannot jointly be satisfied. | §14 | AC-08 | Addressed in draft |
| 22 | edge-case-hunter | The selected collection is empty, null, missing, or not a collection. | §14.1 | AC-05 | Addressed in draft |
| 23 | edge-case-hunter | Configured report limits permit workbook content exceeding worksheet, column, or cell capacity. | §14.1 | AC-09 | Addressed in draft |
| 24 | edge-case-hunter | A synchronous report exceeds routing thresholds only after fetching or rendering begins. | §15 | AC-10 | Addressed in draft |
| 25 | edge-case-hunter | A completed output reaches its expiry time. | §15 | AC-14 | Addressed in draft |
| 26 | edge-case-hunter | Cancellation arrives during upload, or a worker dies after accepting cancellation. | §15.1, §15.3 | AC-12 | Addressed in draft |
| 27 | edge-case-hunter | A worker dies during upload or after object upload but before database completion. | §15.3 | AC-11 | Addressed in draft |
| 28 | edge-case-hunter | An idempotency key is reused after output expiry or execution metadata deletion. | §15.2 | AC-13 | Addressed in draft |
| 29 | edge-case-hunter | Output retention expires while physical cleanup is delayed. | §15.3 | AC-14 | Addressed in draft |
| 30 | edge-case-hunter | A declared XLSX formula references external resources or incorporates untrusted source strings. | §3.3, §14.1, §19 | AC-09 | Addressed in draft |
| 31 | structure | §24 Review items — 209 words | Opening navigation, §24 | Editorial | Adapted: navigation retained instead of renumbering |
| 32 | structure | §23 Acceptance criteria — 210 words | Opening navigation, §23 | Editorial | Adapted: navigation retained instead of renumbering |
| 33 | structure | §16 Public API outline — 101 words; especially “Client authentication is outside the MVP…” | §5, §16 | AC-01 | Addressed in draft |
| 34 | structure | §3.2 Should have — 63 words; related details in §§4.1, 13.2, 15, and 21 | §3.2, §4.1, §13.2, §15, §21, §22 | AC-17 | Addressed in draft |
| 35 | structure | §§7–14 — template model, layout, elements, HTML, fonts, expressions, sources, and rendering; 1,321 words including subsections | Opening section-family guide | Editorial | Adapted: navigation retained instead of renumbering |
| 36 | structure | §4 Architecture and subsections — 200 words; JSON examples in §§7, 7.2, and 13 | §4, §7, §7.2, §13 | Editorial | Preserved |
