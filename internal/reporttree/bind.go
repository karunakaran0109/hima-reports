package reporttree

import (
	"encoding/json"
	"fmt"
	"math/big"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Document and its draw units are fully bound; PDF layout never reads a form
// definition, model references, or raw business data.
type Document struct {
	Width, Height, Top, Right, Bottom, Left float64
	PageHeader, PageFooter, Cover, Closing  []Element
	Body                                    []Unit
}
type Unit struct {
	Content, Continue []Element
	BreakBefore       bool
}
type Element struct {
	Text       string
	Style      Style
	Cells      []Element
	Columns    int
	Gap        float64
	AlignRight bool
}
type Style int

const (
	Normal Style = iota
	Title
	Heading
	Band
	TableHeader
	TableRow
	Total
)

type record map[string]any
type sources struct {
	objects map[string]record
	rows    map[string][]record
}
type context struct {
	alias string
	row   record
	group []record
}

func (p plan) Bind(raw []byte) (Document, error) {
	const pointsPerMM = 72.0 / 25.4
	x := p.paper
	d := Document{Width: x.Width * pointsPerMM, Height: x.Height * pointsPerMM,
		Top: x.Margins.Top * pointsPerMM, Right: x.Margins.Right * pointsPerMM,
		Bottom: x.Margins.Bottom * pointsPerMM, Left: x.Margins.Left * pointsPerMM}
	s, err := p.readSources(raw)
	if err != nil {
		return d, err
	}
	bind := func(sec *section, style Style) ([]Element, error) {
		if sec == nil {
			return nil, nil
		}
		return p.bindSection(*sec, s, context{}, style)
	}
	if d.PageHeader, err = bind(p.pageHead, Band); err != nil {
		return d, err
	}
	if d.PageFooter, err = bind(p.pageFoot, Band); err != nil {
		return d, err
	}
	start, end := []Element{{Text: p.form.Title, Style: Title}}, []Element(nil)
	header, err := bind(p.reportHead, Heading)
	if err != nil {
		return d, err
	}
	start = append(start, header...)
	if p.reportHead != nil && p.reportHead.ReportPlacement == "separate" {
		d.Cover = start
		start = nil
	}
	if end, err = bind(p.reportFoot, Heading); err != nil {
		return d, err
	}
	if p.reportFoot != nil && p.reportFoot.ReportPlacement == "separate" {
		d.Closing = end
		end = nil
	}
	if len(start) > 0 {
		d.Body = append(d.Body, Unit{Content: start})
	}
	addBody := func(sections []section) error {
		for _, sec := range sections {
			var units []Unit
			var e error
			if sec.ReportCollection != "" {
				units, e = p.detailUnits(sec, s, s.rows[sec.ReportCollection])
			} else {
				style := Heading
				if sec.Region == "summary" {
					style = Total
				}
				var els []Element
				els, e = p.bindSection(sec, s, context{}, style)
				units = []Unit{{Content: els}}
			}
			if e != nil {
				return e
			}
			if len(units) > 0 {
				units[0].BreakBefore = sec.ReportBreakBefore
				d.Body = append(d.Body, units...)
			}
		}
		return nil
	}
	if p.groupDetail != nil {
		if err = addBody(p.before); err != nil {
			return d, err
		}
		units, e := p.groupedUnits(s)
		if e != nil {
			return d, e
		}
		d.Body = append(d.Body, units...)
		if err = addBody(p.after); err != nil {
			return d, err
		}
	} else if err = addBody(p.plain); err != nil {
		return d, err
	}
	if len(end) > 0 {
		d.Body = append(d.Body, Unit{Content: end})
	}
	return d, nil
}

func (p plan) readSources(raw []byte) (sources, error) {
	s := sources{objects: map[string]record{}, rows: map[string][]record{}}
	var f struct {
		Data       map[string]json.RawMessage
		Parameters map[string]any
	}
	if err := decode(raw, &f); err != nil {
		return s, err
	}
	if f.Data == nil {
		return s, fmt.Errorf("fixture requires a data object")
	}
	for alias, v := range f.Data {
		if p.models[alias].Alias == "" {
			return s, fmt.Errorf("undeclared source alias %q", alias)
		}
		raw := strings.TrimSpace(string(v))
		switch {
		case strings.HasPrefix(raw, "{"):
			var row record
			if err := decode(v, &row); err != nil {
				return s, fmt.Errorf("decode source %q: %w", alias, err)
			}
			s.objects[alias] = row
		case strings.HasPrefix(raw, "["):
			var rows []record
			if err := decode(v, &rows); err != nil {
				return s, fmt.Errorf("decode source %q: %w", alias, err)
			}
			if len(rows) > maxRows {
				return s, fmt.Errorf("%q exceeds %d rows", alias, maxRows)
			}
			for i, r := range rows {
				if r == nil {
					return s, fmt.Errorf("%q row %d must be an object", alias, i+1)
				}
			}
			s.rows[alias] = rows
		default:
			return s, fmt.Errorf("%q needs an object or a row array", alias)
		}
	}
	for _, sec := range append(append(append([]section{}, p.plain...), p.before...), p.after...) {
		if sec.ReportCollection != "" {
			if _, ok := s.rows[sec.ReportCollection]; !ok {
				return s, fmt.Errorf("collection %q must be a row array", sec.ReportCollection)
			}
		}
	}
	if p.groupDetail != nil {
		if _, ok := s.rows[p.groupDetail.ReportCollection]; !ok {
			return s, fmt.Errorf("group collection %q must be a row array", p.groupDetail.ReportCollection)
		}
	}
	used := map[string]bool{}
	for _, v := range p.form.InputVariables {
		used[v.Name] = true
		raw, exists := f.Parameters[v.Name]
		if !exists && !v.Required {
			continue
		}
		value, ok := raw.(string)
		got, isString := s.objects[v.ModelAlias][v.Property].(string)
		if !ok || value == "" || !isString || got != value {
			return s, fmt.Errorf("parameter %q must match the fixture's bound string property", v.Name)
		}
	}
	for k := range f.Parameters {
		if !used[k] {
			return s, fmt.Errorf("undeclared parameter %q", k)
		}
	}
	return s, nil
}

func (p plan) bindSection(sec section, s sources, c context, style Style) ([]Element, error) {
	var result []Element
	if sec.Title != "" {
		result = append(result, Element{Text: sec.Title, Style: style})
	}
	for _, e := range sec.children {
		b, err := p.bindElement(e, s, c)
		if err != nil {
			return nil, fmt.Errorf("section %q: %w", sec.id, err)
		}
		result = append(result, b)
	}
	return result, nil
}

func (p plan) bindElement(e element, s sources, c context) (Element, error) {
	if e.kind == "slot" {
		f := p.form.Fields[e.field]
		v, err := p.value(f, s, c)
		if err != nil {
			return Element{}, fmt.Errorf("field %q: %w", e.field, err)
		}
		if f.Type != "label" {
			v = f.Label + ": " + v
		}
		return Element{Text: v}, nil
	}
	if e.list != nil {
		return Element{}, fmt.Errorf("list requires repeating detail layout")
	}
	el := Element{Columns: e.columns, Gap: e.gap}
	for _, child := range e.children {
		b, err := p.bindElement(child, s, c)
		if err != nil {
			return el, err
		}
		el.Cells = append(el.Cells, b)
	}
	return el, nil
}

func (p plan) detailUnits(sec section, s sources, rows []record) ([]Unit, error) {
	var list *listProps
	for _, e := range sec.children {
		if e.list != nil {
			list = e.list
		}
	}
	// The executable profile has a table-only detail or ordinary flow nodes;
	// reject mixtures rather than moving content across each list row.
	if list != nil && len(sec.children) != 1 {
		return nil, fmt.Errorf("list must be the sole child of detail %q", sec.id)
	}
	if len(rows) == 0 {
		var content []Element
		if sec.Title != "" {
			content = append(content, Element{Text: sec.Title, Style: Heading})
		}
		return []Unit{{Content: append(content, Element{Text: "No detail rows"})}}, nil
	}
	var result []Unit
	for i, row := range rows {
		c := context{alias: sec.ReportCollection, row: row}
		if list == nil {
			content, err := p.bindSection(sec, s, c, Heading)
			if err != nil {
				return nil, err
			}
			result = append(result, Unit{Content: content})
			continue
		}
		head := Element{Columns: len(list.Columns), Style: TableHeader}
		body := Element{Columns: len(list.Columns), Style: TableRow}
		for _, col := range list.Columns {
			f := p.form.Fields[col.Key]
			v, err := p.value(f, s, c)
			if err != nil {
				return nil, fmt.Errorf("table row %d field %q: %w", i+1, col.Key, err)
			}
			align := f.Type == "decimal" || f.Type == "integer"
			head.Cells = append(head.Cells, Element{Text: col.Label, AlignRight: align})
			body.Cells = append(body.Cells, Element{Text: v, AlignRight: align})
		}
		u := Unit{}
		if i == 0 {
			if sec.Title != "" {
				u.Content = append(u.Content, Element{Text: sec.Title, Style: Heading})
			}
			u.Content = append(u.Content, head)
		} else if list.ReportRepeatColumnHeader {
			u.Continue = []Element{head}
		}
		u.Content = append(u.Content, body)
		result = append(result, u)
	}
	return result, nil
}

func (p plan) groupedUnits(s sources) ([]Unit, error) {
	detail := *p.groupDetail
	rows := append([]record(nil), s.rows[detail.ReportCollection]...)
	if len(rows) == 0 {
		return p.detailUnits(detail, s, rows)
	}
	for i, row := range rows {
		for _, l := range p.groups {
			if value, ok := row[l.key].(string); !ok || strings.TrimSpace(value) == "" {
				return nil, fmt.Errorf("row %d: group key %q needs a nonblank string", i+1, l.key)
			}
		}
	}
	sort.SliceStable(rows, func(i, j int) bool {
		for _, l := range p.groups {
			a, b := rows[i][l.key].(string), rows[j][l.key].(string)
			if a != b {
				return a < b
			}
		}
		return false
	})
	var walk func(int, []record) ([]Unit, error)
	walk = func(level int, rows []record) ([]Unit, error) {
		if level == len(p.groups) {
			return p.detailUnits(detail, s, rows)
		}
		g := p.groups[level]
		var units []Unit
		for from := 0; from < len(rows); {
			to := from + 1
			for to < len(rows) && rows[from][g.key] == rows[to][g.key] {
				to++
			}
			group := rows[from:to]
			next, err := walk(level+1, group)
			if err != nil {
				return nil, err
			}
			c := context{alias: detail.ReportCollection, row: group[0], group: group}
			head, err := p.bindSection(g.head, s, c, Band)
			if err != nil {
				return nil, err
			}
			foot, err := p.bindSection(g.foot, s, c, Band)
			if err != nil {
				return nil, err
			}
			next[0].Content = append(append([]Element{}, head...), next[0].Content...)
			last := len(next) - 1
			next[last].Content = append(next[last].Content, foot...)
			if g.head.ReportRepeatOnPage {
				for i := 1; i < len(next); i++ {
					next[i].Continue = append(append([]Element{}, head...), next[i].Continue...)
				}
			}
			units = append(units, next...)
			from = to
		}
		return units, nil
	}
	return walk(0, rows)
}

func (p plan) value(f field, s sources, c context) (string, error) {
	if f.Type == "label" {
		return f.Label, nil
	}
	if a := f.Aggregate; a != nil {
		var rows []record
		if a.Scope == "group" {
			if c.group == nil || c.alias != a.ModelAlias {
				return "", fmt.Errorf("group aggregate is outside its model group")
			}
			rows = c.group
		} else {
			var ok bool
			rows, ok = s.rows[a.ModelAlias]
			if !ok {
				return "", fmt.Errorf("aggregate source %q is not an array", a.ModelAlias)
			}
		}
		if a.Operation == "count" {
			return strconv.Itoa(len(rows)), nil
		}
		sum := new(big.Int)
		for i, r := range rows {
			z, err := cents(r[a.Property])
			if err != nil {
				return "", fmt.Errorf("aggregate row %d: %w", i+1, err)
			}
			sum.Add(sum, z)
		}
		return displayCents(sum), nil
	}
	b := f.Binding
	row := s.objects[b.ModelAlias]
	if c.alias == b.ModelAlias {
		row = c.row
	}
	v := row[b.Property]
	if f.Type == "decimal" {
		z, err := cents(v)
		if err != nil {
			return "", err
		}
		return displayCents(z), nil
	}
	if f.Type == "integer" {
		n, ok := v.(json.Number)
		if !ok {
			return "", fmt.Errorf("expected integer")
		}
		if _, err := n.Int64(); err != nil {
			return "", fmt.Errorf("expected signed 64-bit integer")
		}
		return n.String(), nil
	}
	str, ok := v.(string)
	if !ok || len(str) > MaxText {
		return "", fmt.Errorf("expected bounded %s string", f.Type)
	}
	if f.Type == "date" {
		if _, err := time.Parse("2006-01-02", str); err != nil {
			return "", fmt.Errorf("expected date YYYY-MM-DD")
		}
	}
	return str, nil
}

var exactDecimal = regexp.MustCompile(`^-?(0|[1-9][0-9]{0,15})(\.[0-9]{1,2})?$`)

func cents(v any) (*big.Int, error) {
	var s string
	switch x := v.(type) {
	case string:
		s = x
	case json.Number:
		s = x.String()
	}
	if len(s) > 20 || !exactDecimal.MatchString(s) {
		return nil, fmt.Errorf("expected an exact decimal with up to two fractional digits")
	}
	w, f, _ := strings.Cut(s, ".")
	n, _ := new(big.Int).SetString(w+f+strings.Repeat("0", 2-len(f)), 10)
	return n, nil
}
func displayCents(n *big.Int) string {
	s := new(big.Int).Abs(n).String()
	if len(s) < 3 {
		s = strings.Repeat("0", 3-len(s)) + s
	}
	if n.Sign() < 0 {
		s = "-" + s
	}
	return s[:len(s)-2] + "." + s[len(s)-2:]
}
