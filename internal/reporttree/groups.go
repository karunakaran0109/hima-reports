package reporttree

import (
	"fmt"
	"slices"
	"strings"
)

// Group keys on a nested band are the full ordered path. A footer without
// keys closes the most recently opened group, as in the original samples.
func (p *plan) compileGroups(body []section) error {
	first, last := -1, -1
	for i, s := range body {
		if s.Region == "groupHeader" && first < 0 {
			first = i
		}
		if s.Region == "groupFooter" {
			last = i
		}
	}
	if first < 0 && last < 0 {
		p.plain = body
		return nil
	}
	if first < 0 || last < first {
		return fmt.Errorf("group header/footer pairing is invalid")
	}
	for _, s := range append(append([]section{}, body[:first]...), body[last+1:]...) {
		if s.Region == "groupHeader" || s.Region == "groupFooter" {
			return fmt.Errorf("unpaired group band")
		}
	}
	p.before, p.after = body[:first], body[last+1:]
	var keys []string
	alias := ""
	open := 0
	for _, s := range body[first : last+1] {
		switch s.Region {
		case "groupHeader":
			if p.groupDetail != nil || len(s.ReportGroupKeys) != len(keys)+1 || !slices.Equal(keys, s.ReportGroupKeys[:len(keys)]) {
				return fmt.Errorf("groupHeader %q must extend the enclosing key path", s.id)
			}
			key := s.ReportGroupKeys[len(keys)]
			a, prop, ok := strings.Cut(key, ":")
			if !ok || p.models[a].Alias == "" || !identifier.MatchString(prop) || (alias != "" && a != alias) || slices.Contains(keys, key) {
				return fmt.Errorf("invalid group key %q", key)
			}
			alias = a
			keys = append(keys, key)
			p.groups = append(p.groups, groupLevel{key: prop, head: s})
			open++
		case "detail":
			if p.groupDetail != nil || open == 0 || s.ReportBreakBefore || (s.ReportCollection != "" && s.ReportCollection != alias) {
				return fmt.Errorf("expected one grouped detail using model %q", alias)
			}
			s.ReportCollection = alias
			p.groupDetail = &s
		case "groupFooter":
			if p.groupDetail == nil || open == 0 || (len(s.ReportGroupKeys) > 0 && !slices.Equal(keys[:open], s.ReportGroupKeys)) {
				return fmt.Errorf("groupFooter %q does not close the innermost group", s.id)
			}
			open--
			p.groups[open].foot = s
		default:
			return fmt.Errorf("unexpected %q inside group", s.Region)
		}
	}
	if p.groupDetail == nil || open != 0 {
		return fmt.Errorf("unclosed group or missing grouped detail")
	}
	return nil
}
