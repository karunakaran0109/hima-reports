package render

import (
	"fmt"
	"strings"

	"hima-reports/internal/bands"
)

const (
	a4Width      = 595
	a4Height     = 842
	maxBandPages = 500
	courierWidth = 0.6
	ink          = "0.09 0.16 0.23"
	accent       = "0.09 0.25 0.40"
	softBlue     = "0.89 0.93 0.97"
)

type placedText struct {
	x, y, size float64
	text       string
}

type block struct {
	height           float64
	text             []placedText
	fill, foreground string
	width            float64
}

func textBand(s string, width, size, inset float64, fill string) (block, error) {
	lines, err := wrapped(s, width-2*inset, size)
	if err != nil {
		return block{}, err
	}
	b := block{height: float64(len(lines))*(size+4) + 2*inset, fill: fill, foreground: ink, width: width}
	for i, l := range lines {
		b.text = append(b.text, placedText{inset, inset + size + float64(i)*(size+4), size, l})
	}
	return b, nil
}

func tableBand(values []string, cols []bands.BoundColumn, fill string, keepDecimals bool) (block, error) {
	const size, inset, leading = 9.0, 5.0, 13.0
	b := block{height: leading + 2*inset, fill: fill, foreground: ink}
	for i, v := range values {
		col := cols[i]
		available := float64(col.Width) - 2*inset
		lines, err := wrapped(v, available, size)
		if err != nil {
			return block{}, err
		}
		if keepDecimals && col.RightAligned && len(lines) > 1 {
			return block{}, fmt.Errorf("amount does not fit in column %q", col.Label)
		}
		h := float64(len(lines))*leading + 2*inset
		if h > b.height {
			b.height = h
		}
		for j, l := range lines {
			x := b.width + inset
			if col.RightAligned {
				x += available - textWidth(l, size)
			}
			b.text = append(b.text, placedText{x, inset + size + float64(j)*leading, size, l})
		}
		b.width += float64(col.Width)
	}
	return b, nil
}

func wrapped(s string, width, size float64) ([]string, error) {
	if err := pdfSupported(s, bands.MaxCellBytes); err != nil {
		return nil, err
	}
	max := int(width / (courierWidth * size))
	if max < 1 {
		return nil, fmt.Errorf("text has no usable width")
	}
	var lines []string
	for len(s) > max {
		i := strings.LastIndexByte(s[:max+1], ' ')
		if i <= 0 {
			i = max
		}
		lines = append(lines, strings.TrimRight(s[:i], " "))
		s = strings.TrimLeft(s[i:], " ")
	}
	return append(lines, s), nil
}

func textWidth(s string, size float64) float64 { return float64(len(s)) * size * courierWidth }

type pageFlow struct {
	body           [][]block
	capacity, used float64
	tableHeader    block
}

func (p *pageFlow) place(next, prefix, continued []block) error {
	// prefix is only used before the first row on page one. continued is
	// introduced only if this block moves to a fresh continuation page.
	extra := prefix
	if len(p.body) == 0 || p.used+height(next) > p.capacity {
		if len(p.body) >= maxBandPages {
			return fmt.Errorf("LAYOUT_OVERFLOW: exceeds %d pages", maxBandPages)
		}
		if len(p.body) > 0 {
			extra = continued
		}
		if height(extra)+p.tableHeader.height+height(next) > p.capacity {
			return fmt.Errorf("LAYOUT_OVERFLOW: row and required adjacent bands cannot fit on an empty page")
		}
		var page []block
		if len(p.body) == 0 {
			// One-time document heading precedes the table on page one.
			page = append(page, extra...)
			page = append(page, p.tableHeader)
		} else {
			// A continued group header follows the repeated table heading.
			page = append(page, p.tableHeader)
			page = append(page, extra...)
		}
		p.body = append(p.body, page)
		p.used = height(page)
	}
	last := len(p.body) - 1
	p.body[last] = append(p.body[last], next...)
	p.used += height(next)
	return nil
}

func height(blocks []block) float64 {
	var h float64
	for _, b := range blocks {
		h += b.height
	}
	return h
}

// BandedPDF paginates the bound fixture without opening files or fetching data.
func BandedPDF(d bands.Document) ([]byte, error) {
	width := float64(a4Width - d.Left - d.Right)
	var repeatedHead, repeatedFoot, first []block
	fixed := func(dst *[]block, s string, size, inset float64, fill string) error {
		if s == "" {
			return nil
		}
		b, err := textBand(s, width, size, inset, fill)
		if err == nil {
			*dst = append(*dst, b)
		}
		return err
	}
	if err := fixed(&repeatedHead, d.PageHeader, 9, 5, softBlue); err != nil {
		return nil, err
	}
	if err := fixed(&repeatedFoot, d.PageFooter, 8, 4, softBlue); err != nil {
		return nil, err
	}
	if err := fixed(&first, d.Title, 19, 5, ""); err != nil {
		return nil, err
	}
	for _, s := range d.DocumentHeader {
		if err := fixed(&first, s, 10, 3, ""); err != nil {
			return nil, err
		}
	}
	first = append(first, block{height: 10})
	var ending []block
	if err := fixed(&ending, d.DocumentFooter, 12, 8, softBlue); err != nil {
		return nil, err
	}
	var labels []string
	for _, c := range d.Columns {
		labels = append(labels, c.Label)
	}
	th, err := tableBand(labels, d.Columns, accent, false)
	if err != nil {
		return nil, err
	}
	th.foreground = "1 1 1"
	var pageNumHeight float64
	if d.PageNumber {
		pageNumHeight = 17
	}
	flow := pageFlow{capacity: a4Height - float64(d.Top+d.Bottom) - height(repeatedHead) - height(repeatedFoot) - pageNumHeight, tableHeader: th}
	if flow.capacity <= 0 {
		return nil, fmt.Errorf("LAYOUT_OVERFLOW: no usable body height")
	}
	if len(d.Groups) == 0 {
		empty, err := textBand("No detail rows", width, 10, 8, "")
		if err != nil {
			return nil, err
		}
		if err = flow.place(append([]block{empty}, ending...), first, nil); err != nil {
			return nil, err
		}
	}
	for gi, g := range d.Groups {
		var header, footer []block
		if err := fixed(&header, g.Header, 10, 5, softBlue); err != nil {
			return nil, err
		}
		if err := fixed(&footer, g.Footer, 10, 6, softBlue); err != nil {
			return nil, err
		}
		var continuation []block
		if d.RepeatGroupHeader && g.Header != "" {
			if err := fixed(&continuation, g.Header+" (continued)", 10, 5, softBlue); err != nil {
				return nil, err
			}
		}
		for ri, row := range g.Rows {
			fill := ""
			if ri%2 == 1 {
				fill = "0.95 0.97 0.98"
			}
			r, err := tableBand(row, d.Columns, fill, true)
			if err != nil {
				return nil, fmt.Errorf("group %d row %d: %w", gi+1, ri+1, err)
			}
			var unit, cont []block
			if ri == 0 {
				unit = append(unit, header...)
			} else {
				cont = continuation
			}
			unit = append(unit, r)
			if ri == len(g.Rows)-1 {
				unit = append(unit, footer...)
				if gi == len(d.Groups)-1 {
					unit = append(unit, ending...)
				}
			}
			if err := flow.place(unit, first, cont); err != nil {
				return nil, err
			}
		}
	}
	pages := make([]string, 0, len(flow.body))
	for i, body := range flow.body {
		var buffer strings.Builder
		top := float64(a4Height - d.Top)
		draw := func(bs []block) {
			for _, b := range bs {
				b.draw(&buffer, float64(d.Left), top)
				top -= b.height
			}
		}
		draw(repeatedHead)
		draw(body)
		top = float64(d.Bottom) + height(repeatedFoot) + pageNumHeight
		draw(repeatedFoot)
		if d.PageNumber {
			label := fmt.Sprintf("Page %d of %d", i+1, len(flow.body))
			b := block{foreground: accent, text: []placedText{{width - textWidth(label, 9) - 4, 12, 9, label}}}
			draw([]block{b})
		}
		pages = append(pages, buffer.String())
	}
	return writePDF(pages, "Courier")
}

func (b block) draw(buffer *strings.Builder, x, top float64) {
	if b.fill != "" {
		fmt.Fprintf(buffer, "%s rg %.2f %.2f %.2f %.2f re f\n", b.fill, x, top-b.height, b.width, b.height)
	}
	if len(b.text) > 0 {
		fmt.Fprintf(buffer, "%s rg\n", b.foreground)
	}
	for _, t := range b.text {
		pdfText(buffer, x+t.x, top-t.y, t.size, t.text)
	}
}
