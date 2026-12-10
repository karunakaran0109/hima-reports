// Package reporttree compiles the report-form JSON used by HIMA. Its output
// does not depend on the CLI, PDF, or the eventual source/queue adapters.
package reporttree

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
)

const MaxText = 1024
const maxRows = 10000

var identifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]{0,63}$`)
var pixels = regexp.MustCompile(`^(0|[1-9][0-9]?)px$`)

type model struct {
	Alias        string
	ModelName    string
	PrimaryModel bool
}
type binding struct {
	ModelAlias string
	Property   string
	Writable   bool
}
type aggregate struct {
	Operation, ModelAlias, Property, Scope string
}
type field struct {
	Type, Label string
	Binding     *binding
	Aggregate   *aggregate
}
type variable struct {
	Name, DataType, ModelAlias, Property string
	Required                             bool
}
type node struct {
	Tag, ID, Field string
	Props          json.RawMessage
	Children       []node
}
type form struct {
	Type, Name, Title, Description, Version, Mode string
	Models                                        []model
	Fields                                        map[string]field
	InputVariables                                []variable
	Template                                      node
}
type paper struct {
	Size          string
	Width, Height float64
	Margins       struct{ Top, Right, Bottom, Left float64 }
}
type sectionProps struct {
	Title, Region, ReportPlacement, ReportCollection string
	ReportGroupKeys                                  []string
	ReportBreakBefore, ReportRepeatOnPage            bool
}
type listProps struct {
	DataSource               struct{ Type, Name string }
	DefaultDisplayMode       string
	ReportRepeatColumnHeader bool
	Columns                  []column
}
type column struct {
	Key, Label string
	Visible    *bool
}
type element struct {
	kind, field string
	children    []element
	columns     int
	gap         float64
	list        *listProps
}
type section struct {
	id string
	sectionProps
	children []element
}
type groupLevel struct {
	key        string
	head, foot section
}
type plan struct {
	form                                       form
	paper                                      paper
	models                                     map[string]model
	before, after, plain                       []section
	reportHead, reportFoot, pageHead, pageFoot *section
	groups                                     []groupLevel
	groupDetail                                *section
}

// IsReportLayout selects report forms (or rejects the obsolete flat layout)
// without changing the distinct legacy customer flex/list input.
func IsReportLayout(raw []byte) bool {
	var probe struct {
		Type          string
		SchemaVersion json.RawMessage
	}
	return json.Unmarshal(raw, &probe) == nil && (probe.Type == "report" || probe.SchemaVersion != nil)
}

func Compile(raw []byte) (plan, error) {
	var p plan
	if err := decode(raw, &p.form); err != nil {
		return p, err
	}
	f := p.form
	if f.Type != "report" || f.Mode != "report" || !identifier.MatchString(f.Name) || f.Title == "" || f.Version == "" {
		return p, fmt.Errorf("expected type/mode report, name, title, and version in report-tree layout")
	}
	p.models = map[string]model{}
	primary := 0
	for _, m := range f.Models {
		if !identifier.MatchString(m.Alias) || !identifier.MatchString(m.ModelName) || p.models[m.Alias].Alias != "" {
			return p, fmt.Errorf("invalid or duplicate model %q", m.Alias)
		}
		p.models[m.Alias] = m
		if m.PrimaryModel {
			primary++
		}
	}
	if len(f.Models) > 0 && primary != 1 {
		return p, fmt.Errorf("expected exactly one primary model")
	}
	hasRef := func(alias, prop string) bool { return p.models[alias].Alias != "" && identifier.MatchString(prop) }
	for k, v := range f.Fields {
		if !identifier.MatchString(k) || v.Label == "" {
			return p, fmt.Errorf("invalid field %q", k)
		}
		switch {
		case v.Type == "label" && v.Binding == nil && v.Aggregate == nil:
		case v.Binding != nil && v.Aggregate == nil && !v.Binding.Writable && hasRef(v.Binding.ModelAlias, v.Binding.Property) &&
			(v.Type == "text" || v.Type == "email" || v.Type == "date" || v.Type == "decimal" || v.Type == "integer"):
		case v.Aggregate != nil && v.Binding == nil:
			a := v.Aggregate
			ok := p.models[a.ModelAlias].Alias != "" && (a.Scope == "report" || a.Scope == "group") &&
				((a.Operation == "count" && a.Property == "" && v.Type == "integer") ||
					(a.Operation == "sum" && hasRef(a.ModelAlias, a.Property) && v.Type == "decimal"))
			if !ok {
				return p, fmt.Errorf("invalid aggregate for field %q", k)
			}
		default:
			return p, fmt.Errorf("invalid field binding for %q", k)
		}
	}
	variables := map[string]bool{}
	for _, v := range f.InputVariables {
		if !identifier.MatchString(v.Name) || variables[v.Name] || v.DataType != "string" || !hasRef(v.ModelAlias, v.Property) {
			return p, fmt.Errorf("invalid input variable %q", v.Name)
		}
		variables[v.Name] = true
	}
	root := f.Template
	var props struct {
		Direction   string
		ReportPaper paper
	}
	if root.Tag != "flex" || root.Field != "" || len(root.Children) == 0 || len(root.Children) > 128 {
		return p, fmt.Errorf("template must be a flex containing 1–128 sections")
	}
	if err := decode(root.Props, &props); err != nil {
		return p, fmt.Errorf("template props: %w", err)
	}
	if props.Direction != "column" {
		return p, fmt.Errorf("root direction must be column")
	}
	p.paper = props.ReportPaper
	if err := validatePaper(p.paper); err != nil {
		return p, err
	}
	ids := map[string]bool{}
	if err := addID(ids, root.ID); err != nil {
		return p, err
	}
	var body []section
	for _, n := range root.Children {
		if n.Tag != "section" || n.Field != "" {
			return p, fmt.Errorf("template children must be section nodes")
		}
		if err := addID(ids, n.ID); err != nil {
			return p, err
		}
		s := section{id: n.ID}
		if err := decode(n.Props, &s.sectionProps); err != nil {
			return p, fmt.Errorf("section %q props: %w", n.ID, err)
		}
		if s.Region == "" {
			s.Region = "detail"
		}
		for _, child := range n.Children {
			e, err := p.compileElement(child, ids, 0, s.ReportCollection)
			if err != nil {
				return p, fmt.Errorf("section %q: %w", n.ID, err)
			}
			if e.list != nil && s.Region != "detail" {
				return p, fmt.Errorf("list is only supported inside detail")
			}
			s.children = append(s.children, e)
		}
		if s.ReportCollection != "" && (s.Region != "detail" || p.models[s.ReportCollection].Alias == "") {
			return p, fmt.Errorf("invalid collection in %q", n.ID)
		}
		if s.ReportPlacement != "" && ((s.Region != "reportHeader" && s.Region != "reportFooter") ||
			(s.ReportPlacement != "inline" && s.ReportPlacement != "separate")) {
			return p, fmt.Errorf("invalid placement in %q", n.ID)
		}
		if s.ReportBreakBefore && s.Region != "detail" {
			return p, fmt.Errorf("page breaks are only supported for detail sections")
		}
		if s.ReportRepeatOnPage && s.Region != "groupHeader" {
			return p, fmt.Errorf("reportRepeatOnPage is only supported for groupHeader")
		}
		if len(s.ReportGroupKeys) > 0 && s.Region != "groupHeader" && s.Region != "groupFooter" {
			return p, fmt.Errorf("group keys require a group band")
		}
		var singleton **section
		switch s.Region {
		case "reportHeader":
			singleton = &p.reportHead
		case "reportFooter":
			singleton = &p.reportFoot
		case "pageHeader":
			singleton = &p.pageHead
		case "pageFooter":
			singleton = &p.pageFoot
		case "detail", "summary", "groupHeader", "groupFooter":
			body = append(body, s)
		default:
			return p, fmt.Errorf("unknown region %q in %q", s.Region, n.ID)
		}
		if singleton != nil {
			if *singleton != nil {
				return p, fmt.Errorf("duplicate %s section", s.Region)
			}
			*singleton = &s
		}
	}
	if err := p.compileGroups(body); err != nil {
		return p, err
	}
	return p, nil
}

func (p plan) compileElement(n node, ids map[string]bool, depth int, collection string) (element, error) {
	e := element{kind: n.Tag, field: n.Field}
	if depth >= 16 || len(n.Children) > 128 {
		return e, fmt.Errorf("layout exceeds nesting or child limits")
	}
	if err := addID(ids, n.ID); err != nil {
		return e, err
	}
	if n.Tag != "slot" && n.Field != "" {
		return e, fmt.Errorf("field belongs only on a slot")
	}
	switch n.Tag {
	case "slot":
		if _, ok := p.form.Fields[n.Field]; !ok || len(n.Children) > 0 {
			return e, fmt.Errorf("invalid slot %q", n.Field)
		}
		if len(n.Props) > 0 {
			if err := decode(n.Props, &struct{}{}); err != nil {
				return e, err
			}
		}
	case "grid", "flex":
		var gap string
		if n.Tag == "grid" {
			var v struct {
				Columns int
				Gap     string
			}
			if err := decode(n.Props, &v); err != nil {
				return e, err
			}
			if v.Columns < 1 || v.Columns > 12 {
				return e, fmt.Errorf("grid needs 1–12 columns")
			}
			e.columns, gap = v.Columns, v.Gap
		} else {
			var v struct{ Direction, Gap string }
			if err := decode(n.Props, &v); err != nil {
				return e, err
			}
			switch v.Direction {
			case "column":
				e.columns = 1
			case "row":
				e.columns = len(n.Children)
			default:
				return e, fmt.Errorf("unsupported flex direction")
			}
			gap = v.Gap
		}
		if e.columns < 1 || e.columns > 12 || len(n.Children) == 0 {
			return e, fmt.Errorf("invalid container geometry")
		}
		if gap != "" {
			if !pixels.MatchString(gap) {
				return e, fmt.Errorf("expected gap in px")
			}
			n, _ := strconv.Atoi(strings.TrimSuffix(gap, "px"))
			e.gap = float64(n) * .75
		}
		for _, c := range n.Children {
			child, err := p.compileElement(c, ids, depth+1, collection)
			if err != nil {
				return e, err
			}
			if child.list != nil {
				return e, fmt.Errorf("list must be a direct detail child")
			}
			e.children = append(e.children, child)
		}
	case "list":
		var l listProps
		if err := decode(n.Props, &l); err != nil {
			return e, err
		}
		if depth != 0 || len(n.Children) != 0 || collection == "" || p.models[collection].ModelName != l.DataSource.Name ||
			l.DataSource.Type != "model" || l.DefaultDisplayMode != "table" || len(l.Columns) < 1 || len(l.Columns) > 12 {
			return e, fmt.Errorf("list must be a table bound to its detail collection model")
		}
		seen := map[string]bool{}
		var visible []column
		for _, c := range l.Columns {
			f, ok := p.form.Fields[c.Key]
			if !ok || f.Binding == nil || f.Binding.ModelAlias != collection || c.Visible == nil || seen[c.Key] || c.Label == "" {
				return e, fmt.Errorf("invalid list column %q", c.Key)
			}
			seen[c.Key] = true
			if *c.Visible {
				visible = append(visible, c)
			}
		}
		if len(visible) == 0 {
			return e, fmt.Errorf("table has no visible columns")
		}
		l.Columns = visible
		e.list = &l
	default:
		return e, fmt.Errorf("unsupported node %q", n.Tag)
	}
	return e, nil
}

func addID(ids map[string]bool, id string) error {
	if id == "" {
		return nil
	}
	if !identifier.MatchString(id) || ids[id] {
		return fmt.Errorf("invalid or duplicate node id %q", id)
	}
	ids[id] = true
	return nil
}

func validatePaper(p paper) error {
	var w, h float64
	switch p.Size {
	case "a4":
		w, h = 210, 297
	case "letter":
		w, h = 215.9, 279.4
	default:
		return fmt.Errorf("reportPaper size must be a4 or letter")
	}
	if p.Width != w || p.Height != h {
		return fmt.Errorf("reportPaper dimensions must match size in mm")
	}
	m := p.Margins
	if m.Top < 0 || m.Right < 0 || m.Bottom < 0 || m.Left < 0 || w-m.Left-m.Right < 30 || h-m.Top-m.Bottom < 30 {
		return fmt.Errorf("invalid reportPaper margins")
	}
	return nil
}

func decode(raw []byte, dst any) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	d.DisallowUnknownFields()
	if err := d.Decode(dst); err != nil {
		return err
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return fmt.Errorf("expected exactly one JSON value")
	}
	return nil
}
