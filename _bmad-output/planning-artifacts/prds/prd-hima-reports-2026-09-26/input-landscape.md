# API reporting landscape — discovery context

Checked 2026-09-26. These are vendor-documented capabilities, not independent performance or reliability verification.

| Comparable | Officially documented model | Relevance to requirements |
|---|---|---|
| jsreport | HTTP REST API covers rendering and entity CRUD. Rendering accepts a template reference plus data/options. Templates use code, commonly HTML and JavaScript templating; vendor lists PDF, Excel and CSV output. | Inference: distinguish template management, input data, and output-specific rendering contracts. JSON request bodies do not establish a declarative JSON layout model. |
| Carbone | Render API merges a document template with JSON data; accepts template IDs, exact version IDs, or inline base64 templates. Returns a render ID by default, or a direct file with `download=true`. Spreadsheet templates can convert to PDF, XLSX and CSV; conversion support depends on input type. | Inference: version pinning and file retrieval semantics are useful discovery topics. Multi-format support does not establish that every layout feature survives each format. |
| DocRaptor | JSON POST API accepts inline content or a content URL, with PDF/XLS/XLSX output types. API parameter documentation describes HTML for PDF and XML for Excel. | Inference: API transport, source document representation, and report-definition schema are different requirements. Its documented type list does not include CSV. |

Sources:
- [jsreport API](https://jsreport.net/learn/api)
- [jsreport getting started](https://jsreport.net/learn/get-started)
- [jsreport format overview](https://jsreport.net/)
- [Carbone generate reports](https://carbone.io/documentation/developer/http-api/generate-reports.html)
- [DocRaptor API parameters](https://docraptor.com/documentation/api)
- [DocRaptor making documents](https://docraptor.com/documentation/api/making_documents)

Discovery implications (inferences, not proposed scope): API-driven generation is an established integration pattern across these examples; the project's intended distinction and primary consuming workflow still require user input. Validate template authorship, format-specific fidelity, immutable version selection, and job/download lifecycle explicitly. These sources do not substantiate tenant isolation, decimal correctness, deterministic bytes, memory ceilings, or throughput targets for this project. No vendor recommendation or MVP decision is made.
