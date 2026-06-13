// Package zenodo is the library behind the zenodo command: the HTTP client,
// request shaping, and the typed data models for Zenodo.
//
// The Zenodo REST API at https://zenodo.org/api is open and requires no
// authentication for public records. The client sets a real User-Agent, paces
// requests, and retries 429/5xx with exponential backoff.
package zenodo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// DefaultUserAgent identifies the client to the Zenodo API.
const DefaultUserAgent = "zenodo/dev (+https://github.com/tamnd/zenodo-cli)"

// ErrNotFound is returned when the API returns no records for the given id.
var ErrNotFound = errors.New("not found")

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://zenodo.org/api",
		UserAgent: DefaultUserAgent,
		Rate:      300 * time.Millisecond,
		Retries:   3,
		Timeout:   30 * time.Second,
	}
}

// Client talks to the Zenodo REST API.
type Client struct {
	httpClient *http.Client
	baseURL    string
	userAgent  string
	rate       time.Duration
	retries    int
	mu         sync.Mutex
	last       time.Time
}

// NewClient returns a Client with the given config.
func NewClient(cfg Config) *Client {
	return &Client{
		httpClient: &http.Client{Timeout: cfg.Timeout},
		baseURL:    cfg.BaseURL,
		userAgent:  cfg.UserAgent,
		rate:       cfg.Rate,
		retries:    cfg.Retries,
	}
}

// get fetches a URL with pacing and retries.
func (c *Client) get(ctx context.Context, rawURL string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, rawURL)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", rawURL, lastErr)
}

func (c *Client) do(ctx context.Context, rawURL string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.rate <= 0 {
		return
	}
	if wait := c.rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}

// getJSON fetches and JSON-decodes into v.
func (c *Client) getJSON(ctx context.Context, rawURL string, v any) error {
	body, err := c.get(ctx, rawURL)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("decode %s: %w", rawURL, err)
	}
	return nil
}

// Search searches Zenodo records by query string.
func (c *Client) Search(ctx context.Context, opts SearchOptions) ([]Record, error) {
	limit := opts.Limit
	if limit <= 0 {
		limit = 10
	}
	sort := opts.Sort
	if sort == "" {
		sort = "bestmatch"
	}

	params := url.Values{}
	params.Set("q", opts.Query)
	params.Set("size", strconv.Itoa(limit))
	params.Set("sort", sort)
	if opts.Type != "" {
		params.Set("type", opts.Type)
	}

	rawURL := c.baseURL + "/records?" + params.Encode()
	return c.fetchList(ctx, rawURL)
}

// Record fetches a single record by Zenodo ID or DOI.
// If id contains "/" it is treated as a DOI and resolved first.
func (c *Client) Record(ctx context.Context, id string) (Record, error) {
	if strings.Contains(id, "/") {
		return c.recordByDOI(ctx, id)
	}
	return c.recordByID(ctx, id)
}

func (c *Client) recordByID(ctx context.Context, id string) (Record, error) {
	rawURL := c.baseURL + "/records/" + url.PathEscape(id)
	var r apiRecord
	if err := c.getJSON(ctx, rawURL, &r); err != nil {
		return Record{}, err
	}
	if r.ID == 0 {
		return Record{}, ErrNotFound
	}
	return apiToRecord(r, 0), nil
}

func (c *Client) recordByDOI(ctx context.Context, doi string) (Record, error) {
	params := url.Values{}
	params.Set("q", "doi:"+doi)
	params.Set("size", "1")
	rawURL := c.baseURL + "/records?" + params.Encode()

	records, err := c.fetchList(ctx, rawURL)
	if err != nil {
		return Record{}, err
	}
	if len(records) == 0 {
		return Record{}, ErrNotFound
	}
	rec := records[0]
	rec.Rank = 0
	return rec, nil
}

// Recent returns the most recently uploaded records.
func (c *Client) Recent(ctx context.Context, opts ListOptions) ([]Record, error) {
	limit := opts.Limit
	if limit <= 0 {
		limit = 10
	}
	params := url.Values{}
	params.Set("sort", "newest")
	params.Set("size", strconv.Itoa(limit))
	if opts.Type != "" {
		params.Set("type", opts.Type)
	}
	rawURL := c.baseURL + "/records?" + params.Encode()
	return c.fetchList(ctx, rawURL)
}

// Popular returns the most downloaded records.
func (c *Client) Popular(ctx context.Context, opts ListOptions) ([]Record, error) {
	limit := opts.Limit
	if limit <= 0 {
		limit = 10
	}
	params := url.Values{}
	params.Set("sort", "mostdownloaded")
	params.Set("size", strconv.Itoa(limit))
	if opts.Type != "" {
		params.Set("type", opts.Type)
	}
	rawURL := c.baseURL + "/records?" + params.Encode()
	return c.fetchList(ctx, rawURL)
}

// Community returns records belonging to the named community slug.
func (c *Client) Community(ctx context.Context, slug string, opts ListOptions) ([]Record, error) {
	limit := opts.Limit
	if limit <= 0 {
		limit = 10
	}
	sort := opts.Sort
	if sort == "" {
		sort = "newest"
	}
	params := url.Values{}
	params.Set("size", strconv.Itoa(limit))
	params.Set("sort", sort)
	if opts.Type != "" {
		params.Set("type", opts.Type)
	}
	rawURL := c.baseURL + "/communities/" + url.PathEscape(slug) + "/records?" + params.Encode()
	return c.fetchList(ctx, rawURL)
}

// fetchList fetches a search/list URL and converts hits to Records.
func (c *Client) fetchList(ctx context.Context, rawURL string) ([]Record, error) {
	var resp searchResponse
	if err := c.getJSON(ctx, rawURL, &resp); err != nil {
		return nil, err
	}
	out := make([]Record, 0, len(resp.Hits.Hits))
	for i, h := range resp.Hits.Hits {
		out = append(out, apiToRecord(h, i+1))
	}
	return out, nil
}
