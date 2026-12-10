package contracts

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestExactQueryNumbers(t *testing.T) {
	q, err := DecodeQueryResponse(strings.NewReader(`{"result":{"items":[{"amount":12345678901234567890.123456789,"empty":null}],"count":1,"currentPage":1,"pageSize":1,"selectedProps":[],"properties":{}}}`))
	if err != nil {
		t.Fatal(err)
	}
	n, ok := q.Items[0]["amount"].(json.Number)
	if !ok || n.String() != "12345678901234567890.123456789" {
		t.Fatalf("precision lost: %#v", q.Items[0]["amount"])
	}
}
