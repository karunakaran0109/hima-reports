package upstream

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"hima-reports/internal/contracts"
)

// Client is a transport adapter for the documented paths. It is intentionally
// not wired to the public API: G1/G3 require destination and tenant-isolation
// evidence before real upstream registration.
type Client struct {
	base    *url.URL
	account string
	http    *http.Client
}

func New(baseURL, account string) (*Client, error) {
	u, err := url.Parse(baseURL)
	if err != nil {
		return nil, err
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Path != "" || account == "" {
		return nil, errors.New("invalid configured upstream origin or account")
	}
	return &Client{base: u, account: account, http: &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}
func (c *Client) FetchForm(ctx context.Context, name string) ([]byte, error) {
	if err := validName(name); err != nil {
		return nil, err
	}
	u := *c.base
	u.Path = "/forms/" + name
	u.RawPath = "/forms/" + url.PathEscape(name)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("x-account", c.account)
	return c.do(req, compilerLimit)
}

const compilerLimit int64 = 2 << 20

func (c *Client) Query(ctx context.Context, name string, requestJSON []byte) (contracts.QueryResult, error) {
	if err := validName(name); err != nil {
		return contracts.QueryResult{}, err
	}
	if len(requestJSON) > 64<<10 {
		return contracts.QueryResult{}, errors.New("query request exceeds limit")
	}
	u := *c.base
	u.Path = "/api/" + name + "/query"
	u.RawPath = "/api/" + url.PathEscape(name) + "/query"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), bytes.NewReader(requestJSON))
	if err != nil {
		return contracts.QueryResult{}, err
	}
	req.Header.Set("x-account", c.account)
	req.Header.Set("Content-Type", "application/json")
	b, err := c.do(req, contracts.MaxJSONBytes)
	if err != nil {
		return contracts.QueryResult{}, err
	}
	return contracts.DecodeQueryResponse(bytes.NewReader(b))
}
func (c *Client) do(req *http.Request, max int64) ([]byte, error) {
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("upstream request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("upstream status %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > max {
		return nil, errors.New("upstream response exceeds limit")
	}
	return b, nil
}
func validName(name string) error {
	if name == "" || len(name) > 128 || name == "." || name == ".." || strings.ContainsAny(name, "/\\?&#%\x00") {
		return errors.New("invalid configured model or form name")
	}
	return nil
}
