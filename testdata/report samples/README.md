# Report layout examples

These JSON files illustrate a **proposed report-tree profile** built from the existing `section`/`slot`/`grid` examples. They are design fixtures, not published template definitions or proof that the current Go renderer supports them. The only executable layout profile today is the separate [customers-list form](../../.specs/sample_form_layout.json), handled by `internal/compiler/list.go`.

| File | Sections and behavior illustrated |
| --- | --- |
| `report-header-footer.json` | Document opening and closing sections, with proposed standalone-page placement |
| `report-page-header-footer.json` | Repeated page bands and a body-page break |
| `report-details.json` | Single-record detail sections with grid and flex containers |
| `report-list.json` | Static checklist grid; it is not a repeating record list |
| `report-group-header-footer.json` | One city group, with header/detail/footer authoring |
| `report-combined.json` | Cover, page bands, group markers, detail, break and closing section |
| `report-summary.json` | Repeating line details plus a report-level sum |
| `report-nested-groups.json` | Country and city group levels, continuation header and overall count |
| `report-sales-order-confirmation.json` | Order information, line table, repeating column header and bottom total for PDF |

The added `aggregate`, `reportCollection`, `reportRepeatColumnHeader`, and `reportRepeatOnPage` keys are **proposed syntax**. Existing `reportPaper`, `reportPlacement`, `reportGroupKeys`, `reportBreakBefore`, `section`, `grid`, and `slot` keys also lack a normative report-tree schema. Their appearance in JSON does not approve their semantics. The Sales Order example omits real query definitions, source completeness policy, numeric rounding profile and export projections until those contracts are settled. It represents layout intent, not an executable production report.

Run `python3 'testdata/report samples/validate_samples.py'` from the repository root to check JSON syntax, unique node IDs, declared slot fields and model references. This structural check does not validate against `.specs/SPEC.md`, call APIs, or render files. See the [sample/spec review](../../_bmad-output/reviews/report-samples-spec-review-2026-12-09.md) for the contract gaps and proposed reconciliation.
