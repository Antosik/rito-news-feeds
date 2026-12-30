package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/Antosik/rito-news-feeds/internal"
	"github.com/Antosik/rito-news/val"
)

//go:embed data.json
var parametersFile []byte

//go:embed locales.json
var localeFile []byte

type statusParameters struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type statusLocale struct {
	Locale string `json:"locale"`
	Title  string `json:"title"`
}

func valStatusEntryToFeedEntry(entry val.StatusEntry) internal.FeedEntry {
	return internal.FeedEntry{
		Title:     entry.Title,
		Summary:   entry.Description,
		Authors:   []string{entry.Author},
		Link:      entry.URL,
		CreatedAt: entry.Date,
		UpdatedAt: entry.Date,
	}
}

func createValStatusFeed(regionID, locale string, titles map[string]string, entries []val.StatusEntry) internal.Feed {
	feedEntries := make([]internal.FeedEntry, len(entries))
	for i, entry := range entries {
		feedEntries[i] = valStatusEntryToFeedEntry(entry)
	}

	ttl, err := strconv.ParseUint(os.Getenv("TTL"), 10, 8)
	if err != nil {
		ttl = 15
	}

	title := titles[locale]
	if title == "" {
		title = titles["en_US"]
	}

	links := internal.FeedLinks{
		Alternate: fmt.Sprintf("https://status.riotgames.com/valorant?region=%s&locale=%s", regionID, locale),
	}

	return internal.Feed{
		Title:    title,
		Links:    links,
		Language: strings.ReplaceAll(locale, "_", "-"),
		TTL:      uint8(ttl),
		Items:    feedEntries,
	}
}

func getStatusParameters() ([]statusParameters, error) {
	var data []statusParameters
	if err := json.Unmarshal(parametersFile, &data); err != nil {
		return nil, fmt.Errorf("can't parse data file: %w", err)
	}

	return data, nil
}

func getStatusLocales() (map[string]string, error) {
	var data []statusLocale
	if err := json.Unmarshal(localeFile, &data); err != nil {
		return nil, fmt.Errorf("can't parse locales file: %w", err)
	}

	titles := make(map[string]string, len(data))
	for _, locale := range data {
		titles[locale.Locale] = locale.Title
	}

	return titles, nil
}
