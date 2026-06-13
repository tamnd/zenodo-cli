package zenodo

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Record is the flat output struct emitted by every zenodo command.
type Record struct {
	Rank        int    `json:"rank"`
	ID          string `json:"id"`
	DOI         string `json:"doi"`
	Title       string `json:"title"`
	Creators    string `json:"creators"`
	Type        string `json:"type"`
	Date        string `json:"date"`
	Downloads   int    `json:"downloads"`
	Views       int    `json:"views"`
	AccessRight string `json:"access_right"`
	URL         string `json:"url"`
}

// Config holds constructor parameters.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Retries   int
	Timeout   time.Duration
}

// SearchOptions controls a Search call.
type SearchOptions struct {
	Query string
	Type  string
	Sort  string
	Limit int
}

// ListOptions controls Recent, Popular, and Community calls.
type ListOptions struct {
	Type  string
	Sort  string
	Limit int
}

// ─── wire types (unexported) ─────────────────────────────────────────────────

type apiRecord struct {
	ID       int64       `json:"id"`
	DOI      string      `json:"doi"`
	Metadata apiMetadata `json:"metadata"`
	Stats    apiStats    `json:"stats"`
	Links    apiLinks    `json:"links"`
}

type apiMetadata struct {
	Title        string       `json:"title"`
	Description  string       `json:"description"`
	Creators     []apiCreator `json:"creators"`
	ResourceType apiResType   `json:"resource_type"`
	PubDate      string       `json:"publication_date"`
	AccessRight  string       `json:"access_right"`
	Keywords     []string     `json:"keywords"`
	Version      string       `json:"version"`
	Language     string       `json:"language"`
	License      apiLicense   `json:"license"`
}

type apiCreator struct {
	Name        string `json:"name"`
	Affiliation string `json:"affiliation"`
}

type apiResType struct {
	Type  string `json:"type"`
	Title string `json:"title"`
}

type apiLicense struct {
	ID string `json:"id"`
}

type apiStats struct {
	Downloads int `json:"downloads"`
	Views     int `json:"views"`
}

type apiLinks struct {
	HTML string `json:"self_html"`
}

type searchResponse struct {
	Hits struct {
		Total int         `json:"total"`
		Hits  []apiRecord `json:"hits"`
	} `json:"hits"`
}

// ─── helpers ─────────────────────────────────────────────────────────────────

func apiToRecord(r apiRecord, rank int) Record {
	idStr := strconv.FormatInt(r.ID, 10)
	u := r.Links.HTML
	if u == "" {
		u = fmt.Sprintf("https://zenodo.org/records/%s", idStr)
	}
	return Record{
		Rank:        rank,
		ID:          idStr,
		DOI:         r.DOI,
		Title:       r.Metadata.Title,
		Creators:    joinCreators(r.Metadata.Creators),
		Type:        r.Metadata.ResourceType.Title,
		Date:        r.Metadata.PubDate,
		Downloads:   r.Stats.Downloads,
		Views:       r.Stats.Views,
		AccessRight: r.Metadata.AccessRight,
		URL:         u,
	}
}

func joinCreators(creators []apiCreator) string {
	if len(creators) == 0 {
		return ""
	}
	n := len(creators)
	cutoff := 3
	etAl := false
	if n > cutoff {
		etAl = true
		n = cutoff
	}
	names := make([]string, n)
	for i := 0; i < n; i++ {
		names[i] = creators[i].Name
	}
	out := strings.Join(names, "; ")
	if etAl {
		out += " et al."
	}
	return out
}
