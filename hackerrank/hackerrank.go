// Package hackerrank is the library behind the hr command: the HTTP client,
// request shaping, and the typed data models for HackerRank.
//
// The public REST API at hackerrank.com/rest is open, no key required.
// Challenges, tracks, and search are all accessible anonymously.
package hackerrank

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// DefaultUserAgent identifies the client to HackerRank.
const DefaultUserAgent = "hr/dev (+https://github.com/tamnd/hackerrank-cli)"

// ErrNotFound is returned when the API returns no results.
var ErrNotFound = errors.New("not found")

// Config holds constructor parameters for Client.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Retries   int
	Timeout   time.Duration
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://www.hackerrank.com",
		UserAgent: DefaultUserAgent,
		Rate:      200 * time.Millisecond,
		Retries:   3,
		Timeout:   30 * time.Second,
	}
}

// Client talks to the HackerRank REST API.
type Client struct {
	http      *http.Client
	baseURL   string
	userAgent string
	rate      time.Duration
	retries   int
	mu        sync.Mutex
	last      time.Time
}

// NewClient returns a Client configured from cfg.
func NewClient(cfg Config) *Client {
	base := strings.TrimRight(cfg.BaseURL, "/")
	return &Client{
		http:      &http.Client{Timeout: cfg.Timeout},
		baseURL:   base,
		userAgent: cfg.UserAgent,
		rate:      cfg.Rate,
		retries:   cfg.Retries,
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

	resp, err := c.http.Do(req)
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

// getJSON fetches a URL and JSON-decodes the body into v.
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

// ── wire types ────────────────────────────────────────────────────────────────

// wireTrack is the nested track object inside a challenge response.
type wireTrack struct {
	Name      string `json:"track_name"`
	Slug      string `json:"track_slug"`
	SubName   string `json:"name"`
	SubSlug   string `json:"slug"`
}

// wireChallenge is the raw API shape returned by the challenges endpoint.
type wireChallenge struct {
	ID             int        `json:"id"`
	Name           string     `json:"name"`
	Slug           string     `json:"slug"`
	DifficultyName string     `json:"difficulty_name"`
	SolvedCount    int        `json:"total_count"`
	Category       string     `json:"category"`
	Track          *wireTrack `json:"track"`
	Preview        string     `json:"preview"`
	MaxScore       int        `json:"max_score"`
}

// challengeResp is the top-level response envelope for challenge lists.
type challengeResp struct {
	Models []wireChallenge `json:"models"`
}

// wireAPITrack is the raw API shape returned by the tracks endpoint.
type wireAPITrack struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// tracksResp is the top-level response envelope for the tracks endpoint.
type tracksResp struct {
	Models []wireAPITrack `json:"models"`
}

// ── public types ──────────────────────────────────────────────────────────────

// Challenge is a HackerRank programming challenge.
type Challenge struct {
	Name       string `json:"name"`
	Slug       string `json:"slug"`
	Difficulty string `json:"difficulty"`
	Track      string `json:"track"`
	Category   string `json:"category"`
	Solved     int    `json:"solved"`
	MaxScore   int    `json:"max_score"`
	Preview    string `json:"preview"`
	URL        string `json:"url"`
}

// Track is a HackerRank topic track (e.g. Algorithms, Python, SQL).
type Track struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// ── API methods ───────────────────────────────────────────────────────────────

// Challenges returns up to limit challenges from the master contest.
func (c *Client) Challenges(ctx context.Context, limit int) ([]Challenge, error) {
	if limit <= 0 {
		limit = 20
	}
	params := url.Values{}
	params.Set("limit", fmt.Sprintf("%d", limit))
	params.Set("offset", "0")
	rawURL := c.baseURL + "/rest/contests/master/challenges?" + params.Encode()

	var resp challengeResp
	if err := c.getJSON(ctx, rawURL, &resp); err != nil {
		return nil, err
	}
	return wireChallenges(resp.Models, c.baseURL), nil
}

// Search searches challenges by query string. It requests a larger page and
// filters in-memory so that the result set matches the query.
func (c *Client) Search(ctx context.Context, query string, limit int) ([]Challenge, error) {
	if limit <= 0 {
		limit = 20
	}
	params := url.Values{}
	params.Set("limit", fmt.Sprintf("%d", limit*4))
	params.Set("offset", "0")
	params.Set("search", query)
	rawURL := c.baseURL + "/rest/contests/master/challenges?" + params.Encode()

	var resp challengeResp
	if err := c.getJSON(ctx, rawURL, &resp); err != nil {
		return nil, err
	}
	all := wireChallenges(resp.Models, c.baseURL)
	// filter in-memory for cases where the API ignores the search param
	lower := strings.ToLower(query)
	var out []Challenge
	for _, ch := range all {
		if strings.Contains(strings.ToLower(ch.Name), lower) ||
			strings.Contains(strings.ToLower(ch.Slug), lower) ||
			strings.Contains(strings.ToLower(ch.Track), lower) ||
			strings.Contains(strings.ToLower(ch.Category), lower) {
			out = append(out, ch)
			if len(out) >= limit {
				break
			}
		}
	}
	if len(out) == 0 {
		return nil, ErrNotFound
	}
	return out, nil
}

// Tracks returns the list of HackerRank topic tracks.
func (c *Client) Tracks(ctx context.Context) ([]Track, error) {
	rawURL := c.baseURL + "/rest/contests/master/tracks"
	var resp tracksResp
	if err := c.getJSON(ctx, rawURL, &resp); err != nil {
		return nil, err
	}
	out := make([]Track, len(resp.Models))
	for i, t := range resp.Models {
		out[i] = Track{Name: t.Name, Slug: t.Slug}
	}
	return out, nil
}

// TrackChallenges returns up to limit challenges in a given track slug.
func (c *Client) TrackChallenges(ctx context.Context, trackSlug string, limit int) ([]Challenge, error) {
	if limit <= 0 {
		limit = 20
	}
	params := url.Values{}
	params.Set("limit", fmt.Sprintf("%d", limit))
	params.Set("offset", "0")
	rawURL := c.baseURL + "/rest/contests/master/tracks/" + url.PathEscape(trackSlug) + "/challenges?" + params.Encode()

	var resp challengeResp
	if err := c.getJSON(ctx, rawURL, &resp); err != nil {
		return nil, err
	}
	if len(resp.Models) == 0 {
		return nil, ErrNotFound
	}
	return wireChallenges(resp.Models, c.baseURL), nil
}

// wireChallenges converts a slice of wireChallenge into Challenge records.
func wireChallenges(ww []wireChallenge, baseURL string) []Challenge {
	out := make([]Challenge, 0, len(ww))
	for _, w := range ww {
		ch := Challenge{
			Name:       w.Name,
			Slug:       w.Slug,
			Difficulty: w.DifficultyName,
			Category:   w.Category,
			Solved:     w.SolvedCount,
			MaxScore:   w.MaxScore,
			Preview:    strings.TrimSpace(w.Preview),
			URL:        baseURL + "/challenges/" + w.Slug + "/problem",
		}
		if w.Track != nil {
			if w.Track.Name != "" {
				ch.Track = w.Track.Name
			} else {
				ch.Track = w.Track.SubName
			}
		}
		out = append(out, ch)
	}
	return out
}
