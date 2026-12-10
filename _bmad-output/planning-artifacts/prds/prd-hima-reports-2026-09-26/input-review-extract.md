# Historical review and forge extraction for PRD

Sources: `_bmad-output/reviews/spec-review-2026-09-23.md`, `_bmad-output/forge/reporting-spec-gaps/gap-coverage.md`, `_bmad-output/forge/reporting-spec-gaps/forge-report.html`.

## Status and authority
- Review is a requirements critique dated 2026-09-23: 36 observations across adversarial (13), edge-case (17), structure (6), with overlaps deliberately retained. It did not inspect implementation or verify dependencies.
- Coverage dispositions say all observations are addressed or editorially adapted/preserved in the revised draft. They are not implemented features, passing tests, or user approvals.
- Forge outcome is CLARIFIED, explicitly not new user locks. No implementation or dependency proof of concept was performed.

## Retained source-confirmed decisions (as reported by forge)
Go; tenant isolation; JSON templates; band layout; private unauthenticated upstream APIs; PDF/XLSX/CSV; sync and async generation; configurable retention; platform-controlled fonts. Optional capabilities remain optional. Cross-check exact wording against current §2.

## Draft contracts and acceptance traceability
- AC-01: upstream tenant boundary plus trusted caller identity/permissions, §§5/16.
- AC-02: decimal arithmetic, rounding, aggregates and arithmetic error behavior, §12.1.
- AC-03: missing/null/unknown/out-of-range parameter validation, §7.1.
- AC-04: reject ambiguous mapping collisions; deterministic dependency/failure handling, §13.1.
- AC-05: completeness/pagination contract, source shape/null/type behavior, empty collection versus invalid data, §§12.1/13.1/13.4/14.1.
- AC-06: immutable published dependencies and retained assets, §§6/12.2.
- AC-07: explicit grouping, ordering, nesting, aggregate scope and header/footer behavior, §8.1.
- AC-08: pagination progress, usable body area and incompatible constraint failure, §14.
- AC-09: XLSX projections/types, native format limits without truncation, safe formula policy, §§3.3/14.1/19.
- AC-10: durable identity and explicit synchronous-overflow/disconnect behavior, §15.
- AC-11: stale worker/upload recovery and orphan cleanup, §15.3.
- AC-12: optional cancellation race and recovery behavior, §§15.1/15.3.
- AC-13: optional idempotency retention and expired-result behavior, §15.2.
- AC-14: execution outcome versus output expiry; download authorization independent of cleanup, §§15/15.3.
- AC-15: revalidation of redirect destination, method and path policy, §13.
- AC-16: bounded intermediate memory/decoded image growth throughout execution, §§19/20.
- AC-17: optional scope labels retained across detailed contracts.
- Editorial: navigation links replace requested renumbering/reorganization; architecture diagram and JSON examples preserved as useful scaffolding.

## Unapproved proposals / surviving product questions
- Decimal profile and business rounding need customer/workload validation.
- Single-response upstream restriction is proposed; source completeness is necessary but precise MVP pagination boundary is not approved here.
- Empty-report defaults remain proposed.
- Idempotency window remains proposed; idempotency/cancellation/retries/tracing must not silently become MVP requirements.
- Memory budgets require representative workload evidence.
- Caller permissions/identity integration, callback contracts, operational objectives, fonts/language coverage remain open (some are product policy, some architecture).
- Byte-identical output is a proposed library selection gate, not demonstrated capability.

## Architecture handoff / evidence needed
Cloud/queue/storage and rendering dependency selection; font suitability; trusted identity integration; recovery and ownership fencing design; callbacks; measured resource budgets and operational objectives. Preserve contractual outcomes in PRD, mechanisms in addendum. No input supplies benchmarks, selected-library evidence, or verified performance claims.

## Rationale worth retaining
- Partial reports can falsely show success and misleading totals; completeness is a correctness requirement.
- Immutable JSON alone does not fix changing assets, fonts, defaults or fragments.
- Execution completion and output availability need separate lifecycle semantics.
- Unfenced retries and untracked uploads risk duplicate results and leaked artifacts.
- Silent workbook truncation and executable interpretation of source data hide correctness/security failures behind successful export.
- Rejecting overlapping source targets avoids completion-order-dependent results.
- Administrative/execution/download authority must be explicit even when authentication itself is delegated.

Do not describe any historical finding as currently unresolved merely because it appears in the old review; verify current contract, then separate its draft wording from approval/evidence status.
