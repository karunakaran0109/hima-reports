package render

import (
	"fmt"
	"strings"

	"hima-reports/internal/reporttree"
)

const (
	maxReportPages = 500
	ink            = "0.09 0.16 0.23"
	accent         = "0.09 0.25 0.40"
	softBlue       = "0.89 0.93 0.97"
)

type placedText struct {
	x, y, size  float64
	text, color string
}
type fillRect struct {
	x, y, w, h float64
	color      string
}
type block struct {
	height float64
	text   []placedText
	fills  []fillRect
}

func (b *block) place(child block, x, y float64) {
	for _, t := range child.text {
		t.x += x
		t.y += y
		b.text = append(b.text, t)
	}
	for _, r := range child.fills {
		r.x += x
		r.y += y
		b.fills = append(b.fills, r)
	}
}
func stack(elements []reporttree.Element, width float64) (block, error) {
	var b block
	for _, e := range elements {
		r, err := measure(e, width, ink)
		if err != nil {
			return b, err
		}
		b.place(r, 0, b.height)
		b.height += r.height
	}
	return b, nil
}
func measure(e reporttree.Element, width float64, color string) (block, error) {
	size, inset, fill := 10.0, 4.0, ""
	switch e.Style {
	case reporttree.Title:
		size, inset = 18, 7
	case reporttree.Heading:
		size, inset = 12, 5
	case reporttree.Band:
		size, inset, fill = 9, 6, softBlue
	case reporttree.Total:
		size, inset, fill = 11, 7, softBlue
	case reporttree.TableHeader:
		fill, color = accent, "1 1 1"
	case reporttree.TableRow:
		fill = "0.95 0.97 0.98"
	}
	var b block
	if e.Columns > 0 {
		w := (width - float64(e.Columns-1)*e.Gap) / float64(e.Columns)
		if w <= 0 {
			return b, fmt.Errorf("LAYOUT_OVERFLOW: grid has no cell width")
		}
		for start := 0; start < len(e.Cells); {
			end := min(start+e.Columns, len(e.Cells))
			h := 0.0
			for i, cell := range e.Cells[start:end] {
				c, err := measure(cell, w, color)
				if err != nil {
					return b, err
				}
				b.place(c, float64(i)*(w+e.Gap), b.height)
				h = max(h, c.height)
			}
			b.height += h
			if end < len(e.Cells) {
				b.height += e.Gap
			}
			start = end
		}
	} else {
		lines, err := wrapText(e.Text, width-2*inset, size)
		if err != nil {
			return b, err
		}
		if e.AlignRight && len(lines) > 1 {
			return b, fmt.Errorf("LAYOUT_OVERFLOW: right-aligned value exceeds its column")
		}
		leading := size + 4
		b.height = float64(len(lines))*leading + 2*inset
		for i, l := range lines {
			x := inset
			if e.AlignRight {
				x = width - inset - float64(len(l))*size*.6
			}
			b.text = append(b.text, placedText{x, inset + size + float64(i)*leading, size, l, color})
		}
	}
	if fill != "" {
		b.fills = append([]fillRect{{0, 0, width, b.height, fill}}, b.fills...)
	}
	return b, nil
}

func wrapText(s string, width, size float64) ([]string, error) {
	if err := pdfSupported(s, reporttree.MaxText); err != nil {
		return nil, err
	}
	n := int(width / (size * .6))
	if n < 1 {
		return nil, fmt.Errorf("LAYOUT_OVERFLOW: text has no usable width")
	}
	var lines []string
	for len(s) > n {
		i := strings.LastIndexByte(s[:n+1], ' ')
		if i <= 0 {
			i = n
		}
		lines = append(lines, strings.TrimRight(s[:i], " "))
		s = strings.TrimLeft(s[i:], " ")
	}
	return append(lines, s), nil
}

type sheet struct {
	body       block
	standalone bool
}

// ReportPDF reserves page bands before placing content; it does not read inputs
// or bind fields. A page count is known before page numbers are written.
func ReportPDF(d reporttree.Document) ([]byte, error) {
	width := d.Width - d.Left - d.Right
	pageHeight := d.Height - d.Top - d.Bottom
	header, err := stack(d.PageHeader, width)
	if err != nil {
		return nil, err
	}
	footer, err := stack(d.PageFooter, width)
	if err != nil {
		return nil, err
	}
	numberHeight := 0.0
	if len(d.PageFooter) > 0 {
		numberHeight = 17
	}
	capacity := pageHeight - header.height - footer.height - numberHeight
	if capacity <= 0 {
		return nil, fmt.Errorf("LAYOUT_OVERFLOW: page bands consume the body")
	}
	var pages []sheet
	push := func(p sheet) error {
		if len(pages) >= maxReportPages {
			return fmt.Errorf("LAYOUT_OVERFLOW: exceeds %d pages", maxReportPages)
		}
		pages = append(pages, p)
		return nil
	}
	special := func(es []reporttree.Element) error {
		if len(es) == 0 {
			return nil
		}
		b, err := stack(es, width)
		if err != nil {
			return err
		}
		if b.height > pageHeight-numberHeight {
			return fmt.Errorf("LAYOUT_OVERFLOW: standalone band does not fit")
		}
		return push(sheet{body: b, standalone: true})
	}
	if err := special(d.Cover); err != nil {
		return nil, err
	}
	var page block
	for _, u := range d.Body {
		b, err := stack(u.Content, width)
		if err != nil {
			return nil, err
		}
		if b.height == 0 {
			continue
		}
		if page.height > 0 && (u.BreakBefore || page.height+b.height > capacity) {
			if err := push(sheet{body: page}); err != nil {
				return nil, err
			}
			page = block{}
			if !u.BreakBefore {
				cont, err := stack(u.Continue, width)
				if err != nil {
					return nil, err
				}
				page = cont
			}
		}
		if page.height+b.height > capacity {
			return nil, fmt.Errorf("LAYOUT_OVERFLOW: content and required bands do not fit")
		}
		page.place(b, 0, page.height)
		page.height += b.height
	}
	if page.height > 0 {
		if err := push(sheet{body: page}); err != nil {
			return nil, err
		}
	}
	if err := special(d.Closing); err != nil {
		return nil, err
	}
	if len(pages) == 0 {
		return nil, fmt.Errorf("report has no visible content")
	}
	streams := make([]string, 0, len(pages))
	for i, p := range pages {
		var content strings.Builder
		top := d.Height - d.Top
		if !p.standalone {
			header.draw(&content, d.Left, top)
			top -= header.height
			footer.draw(&content, d.Left, d.Bottom+numberHeight+footer.height)
		}
		p.body.draw(&content, d.Left, top)
		if numberHeight > 0 {
			label := fmt.Sprintf("Page %d of %d", i+1, len(pages))
			fmt.Fprintf(&content, "%s rg\n", accent)
			pdfText(&content, d.Width-d.Right-float64(len(label))*5.4, d.Bottom+5, 9, label)
		}
		streams = append(streams, content.String())
	}
	return writePDF(streams, "Courier", d.Width, d.Height)
}
func (b block) draw(out *strings.Builder, x, top float64) {
	for _, r := range b.fills {
		fmt.Fprintf(out, "%s rg %.2f %.2f %.2f %.2f re f\n", r.color, x+r.x, top-r.y-r.h, r.w, r.h)
	}
	for _, t := range b.text {
		fmt.Fprintf(out, "%s rg\n", t.color)
		pdfText(out, x+t.x, top-t.y, t.size, t.text)
	}
}
