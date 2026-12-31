package internal

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"time"
)

type memoryStore struct {
	files    map[string]FeedFile
	fail     string
	failRead string
	puts     []string
}

var uploadOrder = []string{"feed.atom", "feed.rss", "feed.jsonfeed", "feed.json"}

func (s *memoryStore) DownloadFile(_ context.Context, key string) (FeedFile, error) {
	if key == s.failRead {
		return FeedFile{}, context.DeadlineExceeded
	}

	file, found := s.files[key]
	if !found {
		return FeedFile{}, fs.ErrNotExist
	}
	return file, nil
}

func (s *memoryStore) UploadFile(_ context.Context, file FeedFile) error {
	s.puts = append(s.puts, file.Name)
	if file.Name == s.fail {
		return context.DeadlineExceeded
	}
	s.files[file.Name] = file
	return nil
}

type story struct {
	UID   string   `json:"uid"`
	URL   string   `json:"url"`
	Title string   `json:"title"`
	Tags  []string `json:"tags"`
	Date  string   `json:"date,omitempty"`
}

func publishStories(t *testing.T, pub Publisher, items []story, kind FeedKind) error {
	t.Helper()

	return Publish(t.Context(), pub, "feed", items, kind, func() Feed {
		var feed Feed
		for _, item := range items {
			feed.Items = append(feed.Items, FeedEntry{Title: item.Title, Link: item.URL})
		}

		return feed
	})
}

func TestPublishComparesContentWithRepeatedURLs(t *testing.T) {
	first := story{UID: "a", URL: "https://example.com/music", Title: "first", Date: "2026-01-01T00:00:00Z"}
	equivalent := first
	equivalent.Date = "2026-01-01T04:00:00.000+04:00"
	equivalent.Tags = []string{}

	second := first
	second.Title = "second"
	edited := first
	edited.Tags = []string{"Patch Notes"}

	store := &memoryStore{files: make(map[string]FeedFile)}
	for _, step := range []struct {
		items []story
		force bool
		puts  int
	}{
		{[]story{first, first, second}, false, 4},
		{[]story{second, first, first}, false, 0},
		{[]story{first, equivalent, second}, false, 0},
		{[]story{first, second, second}, false, 4},
		{[]story{edited, second, second}, false, 4},
		{[]story{edited, second, second}, true, 4},
		{[]story{edited, second, second}, false, 0},
	} {
		store.puts = nil
		err := publishStories(t, Publisher{Store: store, Force: step.force}, step.items, Articles)
		if err != nil || len(store.puts) != step.puts {
			t.Fatalf("%+v: wrote %v, error %v", step, store.puts, err)
		}
	}
}

func TestPublishRetriesAfterPartialUpload(t *testing.T) {
	items := []story{{UID: "a", URL: "https://example.com/a", Title: "a", Date: "2026-01-01T00:00:00Z"}}

	for i, key := range uploadOrder {
		store := &memoryStore{fail: key, files: map[string]FeedFile{"feed.json": {Buffer: []byte("[]")}}}
		pub := Publisher{Store: store}
		err := publishStories(t, pub, items, Articles)
		if !errors.Is(err, context.DeadlineExceeded) || !slices.Equal(store.puts, uploadOrder[:i+1]) ||
			string(store.files["feed.json"].Buffer) != "[]" {
			t.Fatalf("failure at %s: %v, %v", key, store.puts, err)
		}

		store.fail, store.puts = "", nil
		if err := publishStories(t, pub, items, Articles); err != nil || !slices.Equal(store.puts, uploadOrder) {
			t.Fatalf("retry %s: %v, %v", key, store.puts, err)
		}
	}
}

func TestPublishProtectsExistingFeeds(t *testing.T) {
	const old = `[{"uid":"1","url":"https://example.com/1","title":"A","date":"2026-01-01T00:00:00Z"}]`
	const history = `{"items":[{"id":"https://example.com/1","date_published":"2026-01-01T00:00:00Z"}]}`

	for _, kind := range []FeedKind{Articles, Jobs} {
		store := &memoryStore{files: map[string]FeedFile{
			"feed.json":     {Buffer: []byte(old)},
			"feed.jsonfeed": {Buffer: []byte(history)},
		}}
		pub := Publisher{Store: store, Force: true, startedAt: time.Now().UTC()}

		err := publishStories(t, pub, nil, kind)
		if err == nil || !strings.Contains(err.Error(), "refusing to empty") || len(store.puts) != 0 {
			t.Errorf("kind %d: expected refusal to empty feed, got %v, PUTs %v", kind, err, store.puts)
		}
	}
}

func TestPublishProtectsPartialFeeds(t *testing.T) {
	items := []story{{UID: "1", Title: "One", URL: "https://example.com/1", Date: "2026-01-01T00:00:00Z"}}
	for _, kind := range []FeedKind{Articles, Jobs} {
		store := &memoryStore{files: make(map[string]FeedFile), fail: "feed.json"}
		pub := Publisher{Store: store, startedAt: time.Now().UTC()}
		if err := publishStories(t, pub, items, kind); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("kind %d: expected raw upload failure, got %v", kind, err)
		}

		// Even a single surviving format may already have readers.
		for _, key := range []string{"feed.atom", "feed.rss", "feed.jsonfeed"} {
			file, ok := store.files[key]
			if !ok {
				t.Fatalf("kind %d: missing %s after partial upload", kind, key)
			}
			for _, force := range []bool{false, true} {
				partial := &memoryStore{files: map[string]FeedFile{key: file}}
				pub.Store, pub.Force = partial, force
				err := publishStories(t, pub, nil, kind)
				if err == nil || !strings.Contains(err.Error(), key) || len(partial.puts) != 0 {
					t.Errorf("kind %d, %s, force=%t: got %v, PUTs %v", kind, key, force, err, partial.puts)
				}
			}
		}
	}
}

func TestPublishFirstEmptyFeed(t *testing.T) {
	for _, kind := range []FeedKind{Articles, Jobs} {
		store := &memoryStore{files: make(map[string]FeedFile), failRead: "feed.rss"}
		pub := Publisher{Store: store, startedAt: time.Now().UTC()}
		err := publishStories(t, pub, nil, kind)
		if !errors.Is(err, context.DeadlineExceeded) || len(store.puts) != 0 {
			t.Fatalf("kind %d: expected read failure and no PUTs, got %v, %v", kind, err, store.puts)
		}

		store.failRead = ""
		if err := publishStories(t, pub, nil, kind); err != nil || len(store.puts) != 4 {
			t.Fatalf("kind %d: first publication: %v, PUTs %v", kind, err, store.puts)
		}
	}
}

func TestPublishRejectsInvalidPreviousStatus(t *testing.T) {
	for _, data := range []string{"null", "[{}]", "{"} {
		store := &memoryStore{files: map[string]FeedFile{"feed.json": {Buffer: []byte(data)}}}
		err := publishStories(t, Publisher{Store: store, Force: true}, nil, Status)
		if err == nil || len(store.puts) != 0 {
			t.Errorf("previous status %q: expected refusal and no PUTs; got error %v, PUTs %v", data, err, store.puts)
		}
	}
}

func TestPublishAllowsEmptyStatus(t *testing.T) {
	const old = `[{"uid":"1","url":"https://example.com/1","title":"A","date":"2026-01-01T00:00:00Z"}]`

	for _, files := range []map[string]FeedFile{
		{},
		{"feed.json": {Buffer: []byte(old)}},
		{"feed.atom": {Buffer: []byte("<feed><entry/></feed>")}},
	} {
		store := &memoryStore{files: files}
		err := publishStories(t, Publisher{Store: store}, nil, Status)
		if err != nil || !slices.Equal(store.puts, uploadOrder) || string(store.files["feed.json"].Buffer) != "[]\n" {
			t.Errorf("empty status: %v, PUTs %v", err, store.puts)
		}
	}
}

func TestPublishStopsOnMarshalError(t *testing.T) {
	store := &memoryStore{files: make(map[string]FeedFile)}
	items := []struct{ Date time.Time }{{Date: time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)}}

	err := Publish(t.Context(), Publisher{Store: store}, "feed", items, Articles, func() Feed {
		t.Fatal("rendered a feed with an unserializable date")
		return Feed{}
	})

	var marshalError *json.MarshalerError
	if !errors.As(err, &marshalError) || len(store.puts) != 0 {
		t.Fatalf("expected a JSON marshaling error and no PUTs; got error %v, PUTs %v", err, store.puts)
	}
}

func TestPublishRejectsInvalidSourceBeforeUploading(t *testing.T) {
	for _, step := range []struct {
		item story
		want string
	}{
		{story{URL: "https://example.com/a", Title: "A", Date: "2026-01-01T00:00:00Z"}, "missing uid"},
		{story{UID: "a", URL: "https://example.com/a", Title: "A", Date: "yesterday"}, "invalid date"},
	} {
		store := &memoryStore{files: make(map[string]FeedFile)}
		err := publishStories(t, Publisher{Store: store}, []story{step.item}, Articles)
		if err == nil || !strings.Contains(err.Error(), step.want) || len(store.puts) != 0 {
			t.Errorf("expected %q and no PUTs, got %v, PUTs %v", step.want, err, store.puts)
		}
	}
}
