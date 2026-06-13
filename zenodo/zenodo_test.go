package zenodo

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func newTestClient(baseURL string) *Client {
	cfg := DefaultConfig()
	cfg.BaseURL = baseURL
	cfg.Rate = 0
	return NewClient(cfg)
}

func TestGetSendsUserAgent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("request carried no User-Agent")
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	body, err := c.get(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != `{}` {
		t.Errorf("body = %q", body)
	}
}

func TestGetRetriesOn503(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	cfg := DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 5
	c := NewClient(cfg)

	start := time.Now()
	_, err := c.get(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
	if time.Since(start) < 500*time.Millisecond {
		t.Error("retries did not back off")
	}
}

func TestSearchParsesResponse(t *testing.T) {
	const payload = `{
		"hits": {
			"total": {"value": 1},
			"hits": [{
				"id": "1234567",
				"doi": "10.5281/zenodo.1234567",
				"metadata": {
					"title": "Test Dataset",
					"creators": [
						{"name": "Doe, John", "affiliation": "MIT"},
						{"name": "Smith, Jane"},
						{"name": "Lee, Ann"},
						{"name": "Extra, Person"}
					],
					"resource_type": {"type": "dataset", "title": "Dataset"},
					"publication_date": "2024-01-15",
					"access_right": "open"
				},
				"stats": {"downloads": 1234.0, "views": 5678.0},
				"links": {"html": "https://zenodo.org/records/1234567"}
			}]
		}
	}`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(payload))
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	records, err := c.Search(context.Background(), SearchOptions{Query: "test", Limit: 5})
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 {
		t.Fatalf("got %d records, want 1", len(records))
	}
	r := records[0]
	if r.Title != "Test Dataset" {
		t.Errorf("Title = %q, want %q", r.Title, "Test Dataset")
	}
	if r.Creators != "Doe, John; Smith, Jane; Lee, Ann et al." {
		t.Errorf("Creators = %q", r.Creators)
	}
	if r.Downloads != 1234 {
		t.Errorf("Downloads = %d, want 1234", r.Downloads)
	}
	if r.Rank != 1 {
		t.Errorf("Rank = %d, want 1", r.Rank)
	}
}

func TestRecordByDOI(t *testing.T) {
	// First request: DOI search; second request: not used (DOI path uses fetchList only).
	const searchPayload = `{
		"hits": {
			"total": {"value": 1},
			"hits": [{
				"id": "1234567",
				"doi": "10.5281/zenodo.1234567",
				"metadata": {
					"title": "DOI Record",
					"creators": [{"name": "Author, A"}],
					"resource_type": {"type": "dataset", "title": "Dataset"},
					"publication_date": "2024-01-01",
					"access_right": "open"
				},
				"stats": {"downloads": 0, "views": 0},
				"links": {"html": "https://zenodo.org/records/1234567"}
			}]
		}
	}`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(searchPayload))
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	rec, err := c.Record(context.Background(), "10.5281/zenodo.1234567")
	if err != nil {
		t.Fatal(err)
	}
	if rec.ID != "1234567" {
		t.Errorf("ID = %q, want %q", rec.ID, "1234567")
	}
	if rec.Rank != 0 {
		t.Errorf("Rank = %d, want 0 for record command", rec.Rank)
	}
}
