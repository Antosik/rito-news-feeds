package main

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/Antosik/rito-news-feeds/internal"
	"github.com/Antosik/rito-news/val"
)

//go:embed data.json
var parametersFile []byte

type esportsParameters struct {
	Locale string `json:"locale"`
	Title  string `json:"title"`
}

func valEsportsEntryToFeedEntry(entry val.EsportsEntry) internal.FeedEntry {
	return internal.FeedEntry{
		Title:      entry.Title,
		Summary:    entry.Description,
		Authors:    entry.Authors,
		Categories: internal.Categories(entry.Tags),
		Link:       entry.URL,
		Image:      entry.Image,
		CreatedAt:  entry.Date,
		UpdatedAt:  entry.Date,
	}
}

func createValEsportsFeed(parameters esportsParameters, entries []val.EsportsEntry) internal.Feed {
	feedEntries := make([]internal.FeedEntry, len(entries))
	for i, entry := range entries {
		feedEntries[i] = valEsportsEntryToFeedEntry(entry)
	}

	links := internal.FeedLinks{
		Alternate: "https://valorantesports.com/news",
	}

	return internal.Feed{
		Title:    parameters.Title,
		Links:    links,
		Language: parameters.Locale,
		TTL:      internal.TTLFromEnv(),
		Items:    feedEntries,
	}
}

func getEsportsParameters() ([]esportsParameters, error) {
	var data []esportsParameters
	if err := json.Unmarshal(parametersFile, &data); err != nil {
		return nil, fmt.Errorf("can't parse data file: %w", err)
	}

	return data, nil
}
