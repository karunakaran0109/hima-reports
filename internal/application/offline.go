package application

import (
	"bytes"
	"errors"
	"fmt"
	"strings"

	"hima-reports/internal/compiler"
	"hima-reports/internal/contracts"
	"hima-reports/internal/render"
	"hima-reports/internal/reporttree"
)

// RenderFixture is an isolated development path. Live source completeness,
// trusted caller identity and production publishing are separate gated work.
func RenderFixture(layout, data []byte, format string) ([]byte, error) {
	if reporttree.IsReportLayout(layout) {
		if !strings.EqualFold(format, "pdf") {
			return nil, errors.New("report-tree fixtures support PDF only")
		}
		p, err := reporttree.Compile(layout)
		if err != nil {
			return nil, fmt.Errorf("compile report tree: %w", err)
		}
		d, err := p.Bind(data)
		if err != nil {
			return nil, fmt.Errorf("bind report tree: %w", err)
		}
		return render.ReportPDF(d)
	}
	p, err := compiler.CompileList(bytes.NewReader(layout))
	if err != nil {
		return nil, fmt.Errorf("compile layout: %w", err)
	}
	q, err := contracts.DecodeQueryResponse(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode source: %w", err)
	}
	t, err := render.BuildTable(p, q)
	if err != nil {
		return nil, fmt.Errorf("bind rows: %w", err)
	}
	switch strings.ToLower(format) {
	case "csv":
		return render.CSV(t)
	case "xlsx":
		return render.XLSX(t)
	case "pdf":
		return render.PDF(t)
	default:
		return nil, errors.New("unsupported format")
	}
}
