// Package bands compiles the offline subset of band-report-v1 and binds it to
// local data. It has no dependencies on file, queue, API, or PDF adapters.
package bands

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
)

const (
	MaxCellBytes = 1024
	maxRows      = 10000
	maxColumns   = 12
)

var identifier = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]{0,63}$`)
var pathPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]{0,63}\.[A-Za-z][A-Za-z0-9_-]{0,63}$`)

type template struct {
	SchemaVersion string `json:"schemaVersion"`
	TemplateKey   string `json:"templateKey"`
	Name          string `json:"name"`
	Page          struct {
		Size        string `json:"size"`
		Orientation string `json:"orientation"`
		Margin      struct {
			Top    string `json:"top"`
			Right  string `json:"right"`
			Bottom string `json:"bottom"`
			Left   string `json:"left"`
		} `json:"margin"`
	} `json:"page"`
	Bands struct {
		DocumentHeader []label `json:"documentHeader"`
		PageHeader     string  `json:"pageHeader"`
		Detail         struct {
			Collection string   `json:"collection"`
			Columns    []Column `json:"columns"`
		} `json:"detail"`
		GroupHeader *struct {
			Field        string `json:"field"`
			Label        string `json:"label"`
			RepeatOnPage bool   `json:"repeatOnPage"`
		} `json:"groupHeader"`
		GroupFooter *total `json:"groupFooter"`
		PageFooter  struct {
			Text       string `json:"text"`
			PageNumber bool   `json:"pageNumber"`
		} `json:"pageFooter"`
		DocumentFooter *total `json:"documentFooter"`
	} `json:"bands"`
}

type label struct {
	Text  string `json:"text"`
	Field string `json:"field"`
}

type total struct {
	Label string `json:"label"`
	Sum   string `json:"sum"`
}

// Column describes one visible table field and its presentation.
type Column struct {
	Field  string `json:"field"`
	Label  string `json:"label"`
	Width  string `json:"width"`
	Format string `json:"format"`
}

// Plan is the validated, PDF-independent layout and binding configuration.
type Plan struct {
	Top, Right, Bottom, Left int
	columnWidths             []int
	source                   template
}

// IsBandLayout distinguishes versioned band layouts from the legacy list form.
func IsBandLayout(raw []byte) bool {
	var probe struct {
		SchemaVersion json.RawMessage `json:"schemaVersion"`
	}
	return json.Unmarshal(raw, &probe) == nil && probe.SchemaVersion != nil
}

func Compile(raw []byte) (Plan, error) {
	var p Plan
	if err := decode(raw, &p.source); err != nil {
		return Plan{}, err
	}
	t := p.source
	if t.SchemaVersion != "1.0" || !identifier.MatchString(t.TemplateKey) || t.Name == "" || t.Page.Size != "A4" || t.Page.Orientation != "portrait" {
		return Plan{}, errors.New("expected band-report-v1 (schemaVersion 1.0), valid templateKey/name, and A4 portrait")
	}
	var err error
	for _, m := range []struct {
		value  string
		target *int
	}{
		{t.Page.Margin.Top, &p.Top}, {t.Page.Margin.Right, &p.Right},
		{t.Page.Margin.Bottom, &p.Bottom}, {t.Page.Margin.Left, &p.Left},
	} {
		*m.target, err = points(m.value, 18, 180)
		if err != nil {
			return Plan{}, err
		}
	}
	b := t.Bands
	if !identifier.MatchString(b.Detail.Collection) || len(b.Detail.Columns) == 0 || len(b.Detail.Columns) > maxColumns || len(b.DocumentHeader) > 20 {
		return Plan{}, errors.New("detail requires a collection and 1–12 columns; at most 20 document header lines")
	}
	seen := map[string]string{}
	width := 0
	for _, c := range b.Detail.Columns {
		_, duplicate := seen[c.Field]
		if !identifier.MatchString(c.Field) || c.Label == "" || duplicate || (c.Format != "text" && c.Format != "decimal2") {
			return Plan{}, fmt.Errorf("invalid or duplicate detail column %q", c.Field)
		}
		n, err := points(c.Width, 24, 550)
		if err != nil {
			return Plan{}, err
		}
		p.columnWidths = append(p.columnWidths, n)
		width += n
		seen[c.Field] = c.Format
	}
	if width > 595-p.Left-p.Right {
		return Plan{}, errors.New("column widths exceed available page width")
	}
	for _, l := range b.DocumentHeader {
		if l.Field != "" && !pathPattern.MatchString(l.Field) {
			return Plan{}, fmt.Errorf("invalid document header field %q", l.Field)
		}
		if l.Text == "" && l.Field == "" {
			return Plan{}, errors.New("empty document header line")
		}
	}
	if b.GroupHeader != nil && (!identifier.MatchString(b.GroupHeader.Field) || b.GroupHeader.Label == "") {
		return Plan{}, errors.New("groupHeader requires a valid string field and label")
	}
	if b.GroupFooter != nil && b.GroupHeader == nil {
		return Plan{}, errors.New("groupFooter requires groupHeader")
	}
	for _, footer := range []*total{b.GroupFooter, b.DocumentFooter} {
		if footer != nil && (seen[footer.Sum] != "decimal2" || footer.Label == "") {
			return Plan{}, errors.New("a total requires a label and a decimal2 detail column")
		}
	}
	return p, nil
}

var pointValue = regexp.MustCompile(`^[1-9][0-9]{0,2}pt$`)

func points(value string, min, max int) (int, error) {
	if pointValue.MatchString(value) {
		n, _ := strconv.Atoi(value[:len(value)-2])
		if n >= min && n <= max {
			return n, nil
		}
	}
	return 0, fmt.Errorf("expected a whole-point size from %dpt to %dpt, got %q", min, max, value)
}

func decode(raw []byte, dst any) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	d.UseNumber()
	if err := d.Decode(dst); err != nil {
		return err
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return errors.New("expected exactly one JSON value")
	}
	return nil
}
