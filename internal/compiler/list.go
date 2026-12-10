package compiler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

// ListPlan is the first supported normalized layout profile. Future band and
// tree nodes must be compiled explicitly instead of being silently discarded.
type ListPlan struct {
	Name         string
	Version      string
	Title        string
	Description  string
	Model        string
	ModelVersion string
	Columns      []Column
}
type Column struct {
	Key   string
	Label string
}
type form struct {
	Name        string                     `json:"name"`
	Version     string                     `json:"version"`
	Title       string                     `json:"title"`
	Description string                     `json:"description"`
	Mode        string                     `json:"mode"`
	Fields      map[string]json.RawMessage `json:"fields"`
	Models      []struct {
		Alias string `json:"alias"`
		Ref   struct {
			Type    string `json:"type"`
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"ref"`
		Primary bool `json:"primary"`
	} `json:"models"`
	Template node `json:"template"`
}
type node struct {
	Tag      string          `json:"tag"`
	Props    json.RawMessage `json:"props"`
	Children []node          `json:"children"`
}
type listProps struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	DataSource  struct {
		Type    string `json:"type"`
		Name    string `json:"name"`
		Version string `json:"version"`
	} `json:"dataSource"`
	DefaultDisplayMode string `json:"defaultDisplayMode"`
	Columns            []struct {
		Key     string `json:"key"`
		Label   string `json:"label"`
		Visible *bool  `json:"visible"`
	} `json:"columns"`
}

const MaxLayoutBytes int64 = 2 << 20

func CompileList(r io.Reader) (ListPlan, error) {
	b, err := io.ReadAll(io.LimitReader(r, MaxLayoutBytes+1))
	if err != nil {
		return ListPlan{}, err
	}
	if int64(len(b)) > MaxLayoutBytes {
		return ListPlan{}, errors.New("layout exceeds limit")
	}
	if err := onlyKeys(b, "name", "version", "title", "description", "mode", "models", "fields", "template"); err != nil {
		return ListPlan{}, err
	}
	var f form
	if err := json.Unmarshal(b, &f); err != nil {
		return ListPlan{}, fmt.Errorf("layout JSON: %w", err)
	}
	// Current form fixtures use report mode; only the flex/list subset below is accepted.
	if f.Name == "" || f.Version == "" || (f.Mode != "list" && f.Mode != "report") || len(f.Models) != 1 || !f.Models[0].Primary || len(f.Fields) > 0 {
		return ListPlan{}, errors.New("unsupported list layout identity or models")
	}
	m := f.Models[0]
	if m.Alias == "" || m.Ref.Type != "model" || m.Ref.Name == "" || m.Ref.Version == "" {
		return ListPlan{}, errors.New("invalid model reference")
	}
	if f.Template.Tag != "flex" || len(f.Template.Children) != 1 {
		return ListPlan{}, errors.New("unsupported template tree")
	}
	var flex struct {
		Direction string `json:"direction"`
		Gap       string `json:"gap"`
	}
	if err := onlyKeys(f.Template.Props, "direction", "gap"); err != nil {
		return ListPlan{}, err
	}
	if err := json.Unmarshal(f.Template.Props, &flex); err != nil {
		return ListPlan{}, err
	}
	if flex.Direction != "column" || flex.Gap != "md" {
		return ListPlan{}, errors.New("unsupported flex profile")
	}
	n := f.Template.Children[0]
	if n.Tag != "list" || len(n.Children) > 0 {
		return ListPlan{}, errors.New("unsupported list node")
	}
	var props listProps
	if err := onlyKeys(n.Props, "title", "description", "dataSource", "primaryKey", "displayModes", "defaultDisplayMode", "search", "columns"); err != nil {
		return ListPlan{}, err
	}
	if err := json.Unmarshal(n.Props, &props); err != nil {
		return ListPlan{}, err
	}
	if props.DataSource.Type != "model" || props.DataSource.Name != m.Ref.Name || props.DataSource.Version != m.Ref.Version || props.DefaultDisplayMode != "table" {
		return ListPlan{}, errors.New("list dataSource does not match primary table model")
	}
	p := ListPlan{Name: f.Name, Version: f.Version, Title: f.Title, Description: f.Description, Model: m.Ref.Name, ModelVersion: m.Ref.Version}
	if strings.TrimSpace(props.Title) != "" {
		p.Title = props.Title
	}
	if strings.TrimSpace(props.Description) != "" {
		p.Description = props.Description
	}
	seen := map[string]bool{}
	for _, c := range props.Columns {
		if c.Key == "" || seen[c.Key] {
			return ListPlan{}, errors.New("duplicate or empty column key")
		}
		seen[c.Key] = true
		if c.Visible == nil {
			return ListPlan{}, fmt.Errorf("column %s visibility must be explicit", c.Key)
		}
		if *c.Visible {
			if c.Label == "" {
				return ListPlan{}, fmt.Errorf("column %s label required", c.Key)
			}
			p.Columns = append(p.Columns, Column{c.Key, c.Label})
		}
	}
	if len(p.Columns) == 0 {
		return ListPlan{}, errors.New("no visible columns")
	}
	return p, nil
}

func onlyKeys(raw []byte, allowed ...string) error {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return err
	}
	if obj == nil {
		return errors.New("expected object")
	}
	set := make(map[string]bool, len(allowed))
	for _, k := range allowed {
		set[k] = true
	}
	for k := range obj {
		if !set[k] {
			return fmt.Errorf("unsupported layout property %s", k)
		}
	}
	return nil
}
