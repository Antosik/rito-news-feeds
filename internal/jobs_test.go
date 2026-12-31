package internal

import (
	"context"
	"encoding/json"
	"encoding/xml"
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
	original := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	start := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	order := []string{"feed.jsonfeed", "feed.atom", "feed.rss", "feed.json"}

	for i, key := range order {
		t.Run(key, func(t *testing.T) {
			store := &memoryStore{
				files: map[string]FeedFile{"feed.jsonfeed": {Buffer: []byte(history)}},
				fail:  key,
			}
			pub := Publisher{Store: store, startedAt: start}

			err := publishStories(t, pub, jobs, Jobs)
			if !errors.Is(err, context.DeadlineExceeded) || !slices.Equal(store.puts, order[:i+1]) {
				t.Errorf("failure at %s: %v, PUTs %v", key, err, store.puts)
			}

			store.fail = ""
			pub.startedAt = start.Add(time.Hour)
			published := start
			if key == "feed.jsonfeed" {
				// No reader saw the new job until the retry.
				published = pub.startedAt
			}

			for _, force := range []bool{false, true} {
				pub.Force = force
				store.puts = nil
				err := publishStories(t, pub, jobs, Jobs)
				if err != nil || !slices.Equal(store.puts, order) {
					t.Errorf("republish with force=%t: %v, PUTs %v", force, err, store.puts)
				}
				checkJobDates(t, store.files, jobs, []time.Time{original, original, published})
				pub.startedAt = pub.startedAt.Add(time.Hour)
			}
		})
	}
}

func checkJobDates(t *testing.T, files map[string]FeedFile, jobs []story, dates []time.Time) {
	t.Helper()

	var feed JSONFeed
	var atom Atom
	var rss RSS
	if err := json.Unmarshal(files["feed.jsonfeed"].Buffer, &feed); err != nil {
		t.Fatal(err)
	}
	if err := xml.Unmarshal(files["feed.atom"].Buffer, &atom); err != nil {
		t.Fatal(err)
	}
	if err := xml.Unmarshal(files["feed.rss"].Buffer, &rss); err != nil {
		t.Fatal(err)
	}
	if len(feed.Items) != len(jobs) || len(atom.Entries) != len(jobs) || len(rss.Channel.Item) != len(jobs) {
		t.Fatal("expected all jobs in each format")
	}

	for i, want := range dates {
		j, a, r := feed.Items[i], atom.Entries[i], rss.Channel.Item[i]
		if j.ID != jobs[i].URL || j.Published != want.Format(time.RFC3339) ||
			a.Published != j.Published || r.Published != want.Format(time.RFC1123Z) {
			t.Errorf("job %q: JSON Feed %s, Atom %s, RSS %s; want %s", j.ID, j.Published, a.Published, r.Published, want)
		}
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
