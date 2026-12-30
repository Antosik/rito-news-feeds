package internal

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"
)

func TestPublishJobDates(t *testing.T) {
	first := story{UID: "1", Title: "One", URL: "https://example.com/j/Original"}
	second := story{UID: "2", Title: "Two", URL: "https://example.com/j/original"}
	jobs := []story{first, first, second}

	const history = `{"items":[{"id":"https://example.com/j/Original","date_published":"2025-01-02T03:04:05Z"}]}`
	store := &memoryStore{
		files: map[string]FeedFile{"feed.jsonfeed": {Buffer: []byte(history)}},
		fail:  "feed.json",
	}
	pub := Publisher{Store: store, startedAt: time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)}

	type jobDate struct {
		ID        string `json:"id"`
		Published string `json:"date_published"`
	}
	want := []jobDate{
		{first.URL, "2025-01-02T03:04:05Z"},
		{first.URL, "2025-01-02T03:04:05Z"},
		{second.URL, "2026-12-30T12:00:00Z"},
	}

	checkDates := func() {
		t.Helper()

		var feed struct {
			Items []jobDate `json:"items"`
		}
		if err := json.Unmarshal(store.files["feed.jsonfeed"].Buffer, &feed); err != nil {
			t.Fatalf("decode published JSON Feed: %v", err)
		}
		if !slices.Equal(feed.Items, want) {
			t.Fatalf("published jobs: %v; want %v", feed.Items, want)
		}
	}

	if err := publishStories(t, pub, jobs, Jobs); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected partial publication: %v", err)
	}
	checkDates()

	store.fail = ""
	pub.startedAt = pub.startedAt.Add(time.Hour)
	for _, force := range []bool{false, true} {
		pub.Force = force
		store.puts = nil
		err := publishStories(t, pub, jobs, Jobs)
		if err != nil || !slices.Equal(store.puts, uploadOrder) {
			t.Fatalf("republish with force=%t: %v, PUTs %v", force, err, store.puts)
		}
		checkDates()
	}
}

func TestPublishRejectsMissingJobHistory(t *testing.T) {
	jobs := []story{{UID: "1", Title: "One", URL: "https://example.com/j/1"}}
	store := &memoryStore{files: make(map[string]FeedFile)}
	pub := Publisher{Store: store, Force: true, startedAt: time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)}
	if err := publishStories(t, pub, jobs, Jobs); err != nil {
		t.Fatal(err)
	}

	delete(store.files, "feed.jsonfeed")
	store.puts = nil
	for _, data := range []string{
		"",
		"{",
		"{}",
		`{"items":[]}`,
		`{"items":[{"id":"https://example.com/j/1","date_published":"yesterday"}]}`,
		`{"items":[{"id":"https://example.com/j/2","date_published":"2025-01-02T03:04:05Z"}]}`,
	} {
		if data != "" {
			store.files["feed.jsonfeed"] = FeedFile{Buffer: []byte(data)}
		}
		if err := publishStories(t, pub, jobs, Jobs); err == nil || len(store.puts) > 0 {
			t.Fatalf("history %q: wrote %v, error %v", data, store.puts, err)
		}
	}
}
