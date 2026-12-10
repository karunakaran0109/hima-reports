package render

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
)

// PDF is a bounded proof-of-concept renderer for simple ASCII list layouts.
// Rich bands, fonts, totals and G5 vendor selection remain unimplemented.
func PDF(t Table) ([]byte, error) {
	if len(t.Columns) == 0 || len(t.Columns) > 5 {
		return nil, errors.New("PDF list proof supports at most five columns")
	}
	width := (595.0 - 72.0) / float64(len(t.Columns))
	if width < 65 {
		return nil, errors.New("PDF columns too narrow")
	}
	for _, s := range []string{t.Title, t.Description} {
		if err := pdfSupported(s, 80); err != nil {
			return nil, err
		}
	}
	for _, c := range t.Columns {
		if err := pdfSupported(c.Label, int(width/5.5)); err != nil {
			return nil, err
		}
	}
	for _, row := range t.Rows {
		for _, s := range row {
			if err := pdfSupported(s, int(width/5.5)); err != nil {
				return nil, err
			}
		}
	}
	var pages []string
	var content strings.Builder
	line := 0
	start := func() {
		content.Reset()
		line = 0
		pdfText(&content, 36, 800, 14, t.Title)
		pdfText(&content, 36, 782, 9, t.Description)
		line = 0
		for i, c := range t.Columns {
			pdfText(&content, 36+float64(i)*width, 755, 9, c.Label)
		}
	}
	finish := func() { pages = append(pages, content.String()) }
	start()
	for _, row := range t.Rows {
		if line >= 43 {
			finish()
			start()
		}
		y := 735 - float64(line)*16
		for i, v := range row {
			pdfText(&content, 36+float64(i)*width, y, 9, v)
		}
		line++
	}
	finish()
	return writePDF(pages, "Helvetica", 595, 842)
}

func writePDF(pages []string, font string, width, height float64) ([]byte, error) {
	// Object numbers: 1 catalog, 2 pages, 3 font, then page/content pairs.
	count := 3 + 2*len(pages)
	objs := make([]string, count+1)
	objs[1] = "<< /Type /Catalog /Pages 2 0 R >>"
	refs := make([]string, len(pages))
	for i, p := range pages {
		pageID := 4 + 2*i
		streamID := pageID + 1
		refs[i] = fmt.Sprintf("%d 0 R", pageID)
		objs[pageID] = fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.3f %.3f] /Resources << /Font << /F1 3 0 R >> >> /Contents %d 0 R >>", width, height, streamID)
		objs[streamID] = fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(p), p)
	}
	objs[2] = fmt.Sprintf("<< /Type /Pages /Count %d /Kids [%s] >>", len(pages), strings.Join(refs, " "))
	objs[3] = fmt.Sprintf("<< /Type /Font /Subtype /Type1 /BaseFont /%s >>", font)
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	offsets := make([]int, count+1)
	for i := 1; i <= count; i++ {
		offsets[i] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i, objs[i])
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", count+1)
	for i := 1; i <= count; i++ {
		fmt.Fprintf(&b, "%010d 00000 n \n", offsets[i])
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", count+1, xref)
	return b.Bytes(), nil
}
func pdfText(b *strings.Builder, x, y, size float64, s string) {
	fmt.Fprintf(b, "BT /F1 %.0f Tf %.2f %.2f Td (%s) Tj ET\n", size, x, y, pdfEscape(s))
}
func pdfEscape(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r < 32 || r > 126 {
			b.WriteByte('?')
			continue
		}
		if r == '(' || r == ')' || r == '\\' {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}
func pdfSupported(s string, max int) error {
	if len(s) > max {
		return errors.New("PDF proof column or heading overflows; full layout renderer required")
	}
	for _, r := range s {
		if r < 32 || r > 126 {
			return errors.New("PDF proof supports printable ASCII only")
		}
	}
	return nil
}
