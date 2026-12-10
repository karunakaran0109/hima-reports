package application

import (
	"bytes"
	"errors"
	"fmt"
	"strings"

	"hima-reports/internal/compiler"
	"hima-reports/internal/contracts"
	"hima-reports/internal/render"
)

// RenderFixture is an isolated development path. Live source completeness,
// trusted caller identity and production publishing are separate gated work.
func RenderFixture(layout, data []byte, format string) ([]byte, error) {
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
