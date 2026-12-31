package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Antosik/rito-news-feeds/internal"
	"github.com/Antosik/rito-news/riotgames"
)

//go:embed data.json
var parametersFile []byte

type jobsParameters struct {
	Locale string `json:"locale"`
	Title  string `json:"title"`
}

func riotgamesJobsEntryToFeedEntry(entry riotgames.JobsEntry) internal.FeedEntry {
	categories := internal.Categories([]string{entry.Craft.Name, entry.Products, entry.Office.Name})

	return internal.FeedEntry{
		Title:      entry.Title,
		Summary:    strings.Join(categories, " · "),
		Categories: categories,
		Link:       entry.URL,
	}
}

func createRiotGamesJobsFeed(parameters jobsParameters, entries []riotgames.JobsEntry) internal.Feed {
	feedEntries := make([]internal.FeedEntry, len(entries))
	for i, entry := range entries {
		feedEntries[i] = riotgamesJobsEntryToFeedEntry(entry)
	}

	links := internal.FeedLinks{
		Alternate: "https://riotgames.com/" + strings.ToLower(parameters.Locale),
	}

	return internal.Feed{
		Title:    parameters.Title,
		Links:    links,
		Language: parameters.Locale,
		TTL:      internal.TTLFromEnv(),
		Items:    feedEntries,
	}
}

func getJobsParameters() ([]jobsParameters, error) {
	var data []jobsParameters
	if err := json.Unmarshal(parametersFile, &data); err != nil {
		return nil, fmt.Errorf("can't parse data file: %w", err)
	}

	return data, nil
}
