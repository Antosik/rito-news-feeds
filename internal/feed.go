package internal

import (
	"slices"
	"strings"
	"time"
)

func Categories(groups ...[]string) []string {
	var categories []string
	for _, group := range groups {
		for _, value := range group {
			value = strings.TrimSpace(value)
			if value != "" && !slices.Contains(categories, value) {
				categories = append(categories, value)
			}
		}
	}
	return categories
}

type FeedEntry struct {
	Title      string
	Summary    string
	Image      string
	Link       string
	Authors    []string
	Categories []string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func (entry *FeedEntry) Atom() AtomEntry {
	return ConvertFeedEntryToAtomEntry(entry)
}

func (entry *FeedEntry) RSS() RSSEntry {
	return ConvertFeedEntryToRSSEntry(entry)
}

func (entry *FeedEntry) JSONFeed() JSONFeedEntry {
	return ConvertFeedEntryToJSONFeedEntry(entry)
}

func (entry *FeedEntry) String() string {
	return entry.Link
}

type FeedLinks struct {
	Self      string
	Alternate string
}

type Feed struct {
	Title       string
	Description string
	Links       FeedLinks
	Language    string
	TTL         uint8
	Items       []FeedEntry
}

func (feed *Feed) Atom() Atom {
	return ConvertFeedToAtom(feed)
}

func (feed *Feed) RSS() RSS {
	return ConvertFeedToRSS(feed)
}

func (feed *Feed) JSONFeed() JSONFeed {
	return ConvertFeedToJSONFeed(feed)
}
