package upstream

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestExactPathsAccountAndNoRedirect(t *testing.T) {
	calls := 0
	c, err := New("https://api.example.test", "tenant-account")
	if err != nil {
		t.Fatal(err)
	}
	c.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Header.Get("x-account") != "tenant-account" {
			t.Errorf("wrong account")
		}
		var status = 200
		var body string
		switch r.URL.Path {
		case "/forms/customers-list":
			if r.Method != "GET" {
				t.Errorf("wrong form method")
			}
			body = `{"name":"customers-list"}`
		case "/api/customers/query":
			if r.Method != "POST" || r.Header.Get("Content-Type") != "application/json" {
				t.Errorf("wrong query method/type")
			}
			body = `{"result":{"items":[],"count":0,"currentPage":1,"pageSize":0,"selectedProps":[],"properties":{}}}`
		case "/forms/redirect":
			status = 302
		default:
			t.Errorf("wrong path %s", r.URL.Path)
			status = 404
		}
		h := make(http.Header)
		if status == 302 {
			h.Set("Location", "/forms/customers-list")
		}
		return &http.Response{StatusCode: status, Header: h, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})
	if _, err = c.FetchForm(context.Background(), "customers-list"); err != nil {
		t.Fatal(err)
	}
	if _, err = c.Query(context.Background(), "customers", []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	if _, err = c.FetchForm(context.Background(), "redirect"); err == nil {
		t.Fatal("followed redirect")
	}
	if calls != 3 {
		t.Fatalf("unexpected calls: %d", calls)
	}
	if _, err = c.Query(context.Background(), "../admin", []byte(`{}`)); err == nil {
		t.Fatal("accepted traversal")
	}
}
