package contracts

import "testing"

func TestSubmissionVariants(t *testing.T) {
	valid := []string{
		`{"version":"1","clientRequestId":"r1","idempotencyKey":"k1","mode":"render","format":"pdf","reportKey":"sales-order-v1","parameters":{}}`,
		`{"version":"1","clientRequestId":"r2","idempotencyKey":"k2","mode":"preview","format":"csv","previewKey":"p1","parameters":{"orderId":"42"}}`,
	}
	for _, b := range valid {
		if _, err := DecodeSubmission([]byte(b)); err != nil {
			t.Fatal(err)
		}
	}
	invalid := []string{
		`{"version":"1","clientRequestId":"r1","idempotencyKey":"k1","mode":"render","format":"pdf","reportKey":"r","previewKey":"p","parameters":{}}`,
		`{"version":"1","clientRequestId":"r1","idempotencyKey":"k1","mode":"render","format":"pdf","reportKey":"r","tenant":"other","parameters":{}}`,
		`{"version":"1","clientRequestId":"r1","idempotencyKey":"k1","mode":"render","format":"pdf","reportKey":"r"}`,
		`{"version":"1","clientRequestId":"r1","idempotencyKey":"k1","mode":"render","format":"pdf","reportKey":"r","parameters":{}} []`,
	}
	for _, b := range invalid {
		if _, err := DecodeSubmission([]byte(b)); err == nil {
			t.Fatalf("accepted %s", b)
		}
	}
}
