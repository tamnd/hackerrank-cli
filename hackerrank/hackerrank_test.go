package hackerrank_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tamnd/hackerrank-cli/hackerrank"
)

// testClient returns a Client pointed at srv, with pacing disabled.
func testClient(srv *httptest.Server) *hackerrank.Client {
	cfg := hackerrank.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	return hackerrank.NewClient(cfg)
}

func TestChallenges(t *testing.T) {
	payload := map[string]any{
		"models": []map[string]any{
			{
				"id":              1,
				"name":            "Solve Me First",
				"slug":            "solve-me-first",
				"difficulty_name": "Easy",
				"total_count":     5000000,
				"category":        "ai",
				"max_score":       1,
				"preview":         "An easy warm-up challenge.",
				"track": map[string]any{
					"track_name": "Algorithms",
					"track_slug": "algorithms",
					"name":       "Warmup",
					"slug":       "warmup",
				},
			},
		},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "/rest/contests/master/challenges") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(payload)
	}))
	defer srv.Close()

	c := testClient(srv)
	challenges, err := c.Challenges(context.Background(), 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(challenges) != 1 {
		t.Fatalf("got %d challenges, want 1", len(challenges))
	}
	ch := challenges[0]
	if ch.Name != "Solve Me First" {
		t.Errorf("Name = %q, want %q", ch.Name, "Solve Me First")
	}
	if ch.Difficulty != "Easy" {
		t.Errorf("Difficulty = %q, want %q", ch.Difficulty, "Easy")
	}
	if ch.Track != "Algorithms" {
		t.Errorf("Track = %q, want %q", ch.Track, "Algorithms")
	}
	if ch.Solved != 5000000 {
		t.Errorf("Solved = %d, want 5000000", ch.Solved)
	}
	if !strings.Contains(ch.URL, "solve-me-first") {
		t.Errorf("URL = %q, does not contain slug", ch.URL)
	}
}

func TestSearch_notFound(t *testing.T) {
	payload := map[string]any{"models": []any{}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(payload)
	}))
	defer srv.Close()

	c := testClient(srv)
	_, err := c.Search(context.Background(), "zzznomatch", 5)
	if err == nil {
		t.Fatal("expected ErrNotFound, got nil")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("err = %v, want 'not found'", err)
	}
}

func TestSearch_inMemoryFilter(t *testing.T) {
	payload := map[string]any{
		"models": []map[string]any{
			{"id": 1, "name": "Sorting Algo", "slug": "sorting-algo", "difficulty_name": "Medium", "category": "ai", "total_count": 100},
			{"id": 2, "name": "String Reverse", "slug": "string-reverse", "difficulty_name": "Easy", "category": "ai", "total_count": 200},
		},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(payload)
	}))
	defer srv.Close()

	c := testClient(srv)
	results, err := c.Search(context.Background(), "sorting", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("got %d results, want 1", len(results))
	}
	if results[0].Name != "Sorting Algo" {
		t.Errorf("Name = %q, want %q", results[0].Name, "Sorting Algo")
	}
}

func TestTracks(t *testing.T) {
	payload := map[string]any{
		"models": []map[string]any{
			{"id": 3, "name": "Algorithms", "slug": "algorithms"},
			{"id": 15, "name": "Java", "slug": "java"},
		},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "/rest/contests/master/tracks") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(payload)
	}))
	defer srv.Close()

	c := testClient(srv)
	tracks, err := c.Tracks(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 2 {
		t.Fatalf("got %d tracks, want 2", len(tracks))
	}
	if tracks[0].Name != "Algorithms" {
		t.Errorf("tracks[0].Name = %q, want Algorithms", tracks[0].Name)
	}
	if tracks[1].Slug != "java" {
		t.Errorf("tracks[1].Slug = %q, want java", tracks[1].Slug)
	}
}

func TestTrackChallenges(t *testing.T) {
	payload := map[string]any{
		"models": []map[string]any{
			{
				"id":              2532,
				"name":            "Solve Me First",
				"slug":            "solve-me-first",
				"difficulty_name": "Easy",
				"total_count":     5059540,
				"category":        "ai",
				"max_score":       1,
				"track": map[string]any{
					"track_name": "Algorithms",
					"track_slug": "algorithms",
					"name":       "Warmup",
					"slug":       "warmup",
				},
			},
		},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "/tracks/algorithms/challenges") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(payload)
	}))
	defer srv.Close()

	c := testClient(srv)
	challenges, err := c.TrackChallenges(context.Background(), "algorithms", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(challenges) != 1 {
		t.Fatalf("got %d challenges, want 1", len(challenges))
	}
	if challenges[0].Track != "Algorithms" {
		t.Errorf("Track = %q, want Algorithms", challenges[0].Track)
	}
}

func TestTrackChallenges_notFound(t *testing.T) {
	payload := map[string]any{"models": []any{}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(payload)
	}))
	defer srv.Close()

	c := testClient(srv)
	_, err := c.TrackChallenges(context.Background(), "nonexistent", 5)
	if err == nil {
		t.Fatal("expected error for empty track, got nil")
	}
}

func TestClientRetries(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		payload := map[string]any{"models": []any{}}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(payload)
	}))
	defer srv.Close()

	cfg := hackerrank.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 5
	c := hackerrank.NewClient(cfg)

	tracks, err := c.Tracks(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 0 {
		t.Errorf("expected empty tracks, got %d", len(tracks))
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
}
