package contracts

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
)

// QueryResult is the report-facing interpretation of the supplied query response
// schema. Item fields remain model-specific; metadata is never treated as rows.
type QueryResult struct {
	Items         []map[string]any
	Count         int64
	CurrentPage   int64
	PageSize      int64
	SelectedProps []any
	Properties    map[string]any
}

const MaxJSONBytes int64 = 32 << 20

func DecodeQueryResponse(r io.Reader) (QueryResult, error) {
	raw, err := io.ReadAll(io.LimitReader(r, MaxJSONBytes+1))
	if err != nil {
		return QueryResult{}, err
	}
	if int64(len(raw)) > MaxJSONBytes {
		return QueryResult{}, errors.New("query response exceeds limit")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var root map[string]json.RawMessage
	if err := dec.Decode(&root); err != nil {
		return QueryResult{}, fmt.Errorf("query JSON: %w", err)
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return QueryResult{}, errors.New("query JSON has trailing content")
	}
	if root == nil {
		return QueryResult{}, errors.New("query root must be an object")
	}
	var result map[string]json.RawMessage
	if len(root["result"]) == 0 || string(root["result"]) == "null" {
		return QueryResult{}, errors.New("missing result object")
	}
	if err := json.Unmarshal(root["result"], &result); err != nil || result == nil {
		return QueryResult{}, errors.New("result must be an object")
	}
	var out QueryResult
	if err := decodeNumberPreserving(result, "items", &out.Items); err != nil {
		return QueryResult{}, err
	}
	if out.Items == nil {
		return QueryResult{}, errors.New("result.items must be an array")
	}
	for i, row := range out.Items {
		if row == nil {
			return QueryResult{}, fmt.Errorf("result.items[%d] must be an object", i)
		}
	}
	if out.Count, err = requiredInt(result, "count"); err != nil {
		return QueryResult{}, err
	}
	if out.CurrentPage, err = requiredInt(result, "currentPage"); err != nil {
		return QueryResult{}, err
	}
	if out.PageSize, err = requiredInt(result, "pageSize"); err != nil {
		return QueryResult{}, err
	}
	if err := decodeNumberPreserving(result, "selectedProps", &out.SelectedProps); err != nil {
		return QueryResult{}, err
	}
	if out.SelectedProps == nil {
		return QueryResult{}, errors.New("result.selectedProps must be an array")
	}
	if err := decodeNumberPreserving(result, "properties", &out.Properties); err != nil {
		return QueryResult{}, err
	}
	if out.Properties == nil {
		return QueryResult{}, errors.New("result.properties must be an object")
	}
	return out, nil
}

func decodeRequired(m map[string]json.RawMessage, k string, dst any) error {
	b, ok := m[k]
	if !ok || string(b) == "null" {
		return fmt.Errorf("missing result.%s", k)
	}
	if err := json.Unmarshal(b, dst); err != nil {
		return fmt.Errorf("invalid result.%s: %w", k, err)
	}
	return nil
}
func decodeNumberPreserving(m map[string]json.RawMessage, k string, dst any) error {
	b, ok := m[k]
	if !ok || string(b) == "null" {
		return fmt.Errorf("missing result.%s", k)
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("invalid result.%s: %w", k, err)
	}
	return nil
}
func requiredInt(m map[string]json.RawMessage, k string) (int64, error) {
	b, ok := m[k]
	if !ok || string(b) == "null" {
		return 0, fmt.Errorf("missing result.%s", k)
	}
	var n json.Number
	if err := json.Unmarshal(b, &n); err != nil {
		return 0, fmt.Errorf("result.%s must be an integer", k)
	}
	v, err := n.Int64()
	if err != nil || v < math.MinInt64 {
		return 0, fmt.Errorf("result.%s must be a signed integer", k)
	}
	return v, nil
}
