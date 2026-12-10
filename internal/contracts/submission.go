package contracts

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

const MaxSubmissionBytes = 64 << 10

type SubmitReport struct {
	Version         string                     `json:"version"`
	ClientRequestID string                     `json:"clientRequestId"`
	IdempotencyKey  string                     `json:"idempotencyKey"`
	Mode            string                     `json:"mode"`
	Format          string                     `json:"format"`
	ReportKey       string                     `json:"reportKey,omitempty"`
	PreviewKey      string                     `json:"previewKey,omitempty"`
	Parameters      map[string]json.RawMessage `json:"parameters"`
}

// DecodeSubmission checks transport-independent shape only. Identity, typed
// parameters, publication and policy profiles are validated by the eventual
// application service; passing this check is not acceptance as a job.
func DecodeSubmission(b []byte) (SubmitReport, error) {
	if len(b) == 0 || len(b) > MaxSubmissionBytes {
		return SubmitReport{}, errors.New("submission size invalid")
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var s SubmitReport
	if err := dec.Decode(&s); err != nil {
		return SubmitReport{}, fmt.Errorf("submission JSON: %w", err)
	}
	if dec.Decode(new(any)) != io.EOF {
		return SubmitReport{}, errors.New("submission has trailing content")
	}
	if s.Version != "1" || !safeID(s.ClientRequestID) || !safeID(s.IdempotencyKey) {
		return SubmitReport{}, errors.New("invalid submission version or request identifiers")
	}
	if s.Format != "pdf" && s.Format != "xlsx" && s.Format != "csv" {
		return SubmitReport{}, errors.New("unsupported format")
	}
	switch s.Mode {
	case "render":
		if !safeID(s.ReportKey) || s.PreviewKey != "" {
			return SubmitReport{}, errors.New("render requires only reportKey")
		}
	case "preview":
		if !safeID(s.PreviewKey) || s.ReportKey != "" {
			return SubmitReport{}, errors.New("preview requires only previewKey")
		}
	default:
		return SubmitReport{}, errors.New("unsupported mode")
	}
	if s.Parameters == nil {
		return SubmitReport{}, errors.New("parameters object required")
	}
	for k, v := range s.Parameters {
		if k == "" || len(k) > 128 || strings.ContainsAny(k, "\x00\r\n") {
			return SubmitReport{}, errors.New("invalid parameter name")
		}
		dec := json.NewDecoder(bytes.NewReader(v))
		dec.UseNumber()
		var x any
		if err := dec.Decode(&x); err != nil {
			return SubmitReport{}, fmt.Errorf("parameter %s: %w", k, err)
		}
	}
	return s, nil
}
func safeID(s string) bool {
	if s == "" || len(s) > 128 {
		return false
	}
	for _, r := range s {
		if r < 33 || r > 126 {
			return false
		}
	}
	return true
}
