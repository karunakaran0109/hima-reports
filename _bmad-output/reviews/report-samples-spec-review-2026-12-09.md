# Report samples versus current specification — 2026-12-09

> **Later decision:** The user selected the original samples as the executable [report-tree contract](../../.specs/REPORT-TREE.md). The offline PDF implementation now accepts them directly. The text below records the earlier state.


**Finding:** The spec covers the report *capabilities* shown by the nine JSON examples, but it does **not** yet define the JSON contract needed to load and render those examples. They should be treated as illustrative report-tree fixtures. The current Go compiler rejects them, which is preferable to silently dropping sections. This review does not approve the proposed keys or amend the spec, PRD or architecture.

## Coverage by example

| Example | Capability in current requirements | JSON/runtime match |
| --- | --- | --- |
| `report-header-footer.json` | Document header/footer required (§3, §8) | `reportHeader`/`reportFooter` and `reportPlacement` undefined; standalone cover/closing-page behavior unspecified |
| `report-page-header-footer.json` | Page bands and forced page break required (§3, §9, §14) | `region` and `reportBreakBefore` undefined |
| `report-details.json` | Detail and row/column flow required (§3, §8) | `section`/`grid`/`slot`, `fields.binding` and numeric paper dimensions undefined |
| `report-list.json` | Static labels/layout fit general elements | This is a static grid, not a data list; no runtime profile for it |
| `report-group-header-footer.json` | Group bands required (§3, §8.1) | `reportGroupKeys` string syntax, group/footers pairing and repetition undefined |
| `report-combined.json` | Required regions and break combined | Multiple undefined keys and unscoped detail/group sections |
| `report-summary.json` | Report summary and aggregate required (§8.1, §12.1) | `fields.aggregate` and `reportCollection` are new proposals; rounding/empty rules unapproved |
| `report-nested-groups.json` | Nested groups and repeat on page required (AC-07) | Group ordering, typed key descriptors, pairing and `reportRepeatOnPage` undefined |
| `report-sales-order-confirmation.json` | Confirmed Sales Order PDF scenario (PRD FR-2) | Layout intent matches, but line source dependency, completeness, total policy and table-header flag lack contracts |

## Findings, ordered by implementation impact

1. **High — a third input profile is implicit.** [Spec §7](../../.specs/SPEC.md) shows a top-level `schemaVersion/templateKey/page/parameters/dataSources/bands/exports` definition. The [supplied list form](../../.specs/sample_form_layout.json) uses `name/version/mode/models/fields/template`, with `models[].ref` and a `flex/list` tree. These nine report samples instead add `type: report`, `mode: report`, `models[].modelName/primaryModel`, `inputVariables`, `fields.binding`, and a `flex/section/grid/slot` tree. [Architecture AD-7](../planning-artifacts/architecture/architecture-hima-reports-2026-10-21/ARCHITECTURE-SPINE.md) names only `form-tree-v1` and `band-report-v1`; it does not define how these report-tree nodes compile. The [current compiler](../../internal/compiler/list.go) accepts only one `mode: list` primary model and one `flex/list` child, so all nine examples are unsupported. **Reconcile:** define a versioned `report-tree-v1` profile or revise the examples to the band schema; publish a strict schema, compiler mapping and invalid-fixture tests. Do not infer support from valid JSON alone.

2. **High — region and pagination semantics are not specified.** The examples use `region: reportHeader/reportFooter/pageHeader/pageFooter/groupHeader/groupFooter/summary`, omitted `region` for some details, `reportPlacement: separate|inline`, `reportBreakBefore`, `reportRepeatOnPage` and `reportRepeatColumnHeader`. [Spec §8 and §14](../../.specs/SPEC.md) defines band behavior, forced breaks and repeated headers, but not these properties. A proposed mapping is `reportHeader → documentHeader`, `reportFooter → documentFooter`, and explicit `detail/summary/pageHeader/pageFooter/groupHeader/groupFooter` to matching bands. `separate` must specify whether it consumes its own first/last page, how page bands and numbering apply, and what happens for empty reports. An omitted region must have a defined default or fail. In `report-combined.json`, a group footer lacks group keys, so pairing is ambiguous. **Reconcile:** define region cardinality/order, placement, break precedence, repeated-table headers and group continuation behavior in fixtures before rendering.

3. **High — data selection and source relationships are absent.** The samples declare model names and field bindings but no registered source definitions, query requests, item contracts, source target aliases, completeness policy or dependency graph. The Sales Order needs an order query and a line query bound to the accepted order ID; the JSON currently cannot express or verify that relation. [PRD FR-3/FR-10](../planning-artifacts/prds/prd-hima-reports-2026-09-26/prd.md) and [architecture AD-8/AD-9](../planning-artifacts/architecture/architecture-hima-reports-2026-10-21/ARCHITECTURE-SPINE.md) require those contracts, using `POST /api/{name}/query`, `x-account` and `result.items`, with no automatic upstream pagination. **Reconcile:** decide whether report-tree JSON contains source declarations or references an operator-owned ReportDefinition; pin model/version claims and query bindings. Keep account/endpoint authority outside caller-controlled layout content.

4. **High — grouping, totals and export shape need explicit rules.** [Spec §8.1](../../.specs/SPEC.md) requires typed, ordered group keys, null placement, stable sorting, aggregate scope and group-footer close order. A string such as `customer:city` alone cannot express all of this. `fields.aggregate` in the new samples is illustrative, not an expression schema; the Sales Order total needs a confirmed decimal/rounding stage and null policy (PRD OQ-5/G4). [Spec §14.1](../../.specs/SPEC.md) requires explicit XLSX/CSV projections for band reports; all nine report samples omit `exports`. **Reconcile:** define typed group descriptors, aggregate AST/binding and per-format projections. If a template is PDF-only, declare supported formats and reject other requests clearly.

5. **Medium — units and paper sizing conflict.** The examples use numeric `reportPaper.width/height/margins`, lowercase `a4`/`letter`, and `8px` gaps. [Spec §7/§8](../../.specs/SPEC.md) uses paper size `A4`, margins such as `15mm`, and dimensions in pt/mm/cm/in/percent; it does not define px. The older list fixture uses `gap: md`, mapped to 8pt only as a proposed architecture profile. **Reconcile:** define units, accepted paper identifiers, unit conversion and which dimension wins if size and width/height disagree. Reject unsupported units explicitly.

6. **Medium — sample assertions need executable fixtures.** `report-group-header-footer.json` previously stated that the current renderer displays bands once; that claim was corrected because the current renderer cannot load this profile. None of the examples includes source-response, expected-page, total or XLSX/CSV fixtures. The new structural checker confirms only JSON/field/model consistency. **Reconcile:** add approved model responses and expected one-page/multipage outcomes for Sales Order and nested groups; test no missing/duplicate rows, repeated headers and aggregate scope (AC-02/07/08). Real API response semantics and library performance remain G3/G5 evidence work.

## Practical next contract step

The template/compiler owner should choose **one** canonical authoring representation for reports. If the existing `section`/`slot` form tree is the desired API payload, record it as `report-tree-v1`, define each key above, and compile it to the same ReportPlan as the spec's band profile. The product/source owners must supply a real Sales Order form and per-model response examples before treating the proposed Sales Order sample as accepted. Until then, preserve the samples as design fixtures and keep live publication gated by G2–G4.

## Verification

`python3 'testdata/report samples/validate_samples.py'` passed for all nine JSON files. It checks syntax, declared slot fields, model aliases, group-key references and unique node IDs. It does not validate report behavior. No spec, PRD, architecture or runtime parser was changed by this review.
