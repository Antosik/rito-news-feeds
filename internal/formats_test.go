package internal

import (
	"encoding/json"
	"encoding/xml"
	"slices"
	"testing"
	"time"
)

func TestFeedFormats(t *testing.T) {
	const link = `https://www.riotgames.com/tr/haberler/VALORANT'ın yeni yılı için sahne hazır.?q=a&b=x#y`
	date := time.Date(2026, 1, 6, 14, 15, 0, 0, time.UTC)
	entry := FeedEntry{
		Title:      "Article",
		Link:       link,
		CreatedAt:  date,
		UpdatedAt:  date,
		Categories: Categories([]string{"Game Updates"}, []string{"Patch Notes", "", " Game Updates "}),
	}
	feed := Feed{Title: "News", Language: "tr", Items: []FeedEntry{entry}}

	files, err := generateFeedFiles(feed, "data.rito.news", "riotgames/tr/news", Articles.formats())
	if err != nil || len(files) != 3 {
		t.Fatalf("generated %d formats: %v", len(files), err)
	}

	var (
		atom Atom
		rss  struct {
			Channel struct {
				Self AtomLink   `xml:"http://www.w3.org/2005/Atom link"`
				Item []RSSEntry `xml:"item"`
			} `xml:"channel"`
		}
		jf JSONFeed
	)

	for _, file := range files {
		var err error
		var suffix string
		switch file.MimeType {
		case "application/atom+xml":
			suffix = ".atom"
			err = xml.Unmarshal(file.Buffer, &atom)
		case "application/rss+xml":
			suffix = ".rss"
			err = xml.Unmarshal(file.Buffer, &rss)
		case "application/feed+json":
			suffix = ".jsonfeed"
			err = json.Unmarshal(file.Buffer, &jf)
		default:
			t.Fatalf("unexpected format %q", file.MimeType)
		}
		if err != nil {
			t.Fatal(err)
		}
		if file.Name != "riotgames/tr/news"+suffix {
			t.Errorf("unexpected filename %q for %s", file.Name, file.MimeType)
		}
	}

	const base = "https://data.rito.news/riotgames/tr/news"
	if atom.ID != base+".atom" || rss.Channel.Self.Href != base+".rss" || jf.FeedURL != base+".jsonfeed" {
		t.Errorf("feed URLs: %q, %q, %q", atom.ID, rss.Channel.Self.Href, jf.FeedURL)
	}

	if len(atom.Entries) != 1 || len(rss.Channel.Item) != 1 || len(jf.Items) != 1 {
		t.Fatal("expected one entry per format")
	}

	a, r, j := atom.Entries[0], rss.Channel.Item[0], jf.Items[0]
	if a.ID != link || r.GUID != link || j.ID != link || j.URL != link {
		t.Fatalf("IDs: %q, %q, %q", a.ID, r.GUID, j.ID)
	}

	if j.ContentText != "Article" || !slices.Equal(j.Tags, []string{"Game Updates", "Patch Notes"}) ||
		!slices.Equal(j.Tags, r.Category) || len(a.Category) != 2 || a.Category[1].Label != "Patch Notes" {
		t.Fatalf("unexpected content: %+v, %+v, %+v", j, a.Category, r.Category)
	}

	if a.Published != date.Format(time.RFC3339) || j.Published != a.Published || r.Published != date.Format(time.RFC1123Z) {
		t.Fatal("inconsistent published dates")
	}
}
