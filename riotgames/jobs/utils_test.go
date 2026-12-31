package main

import (
	"slices"
	"testing"

	"github.com/Antosik/rito-news/riotgames"
)

func TestRiotGamesJobsEntryToFeedEntry(t *testing.T) {
	for _, tt := range []struct {
		name       string
		craft      string
		product    string
		office     string
		summary    string
		categories []string
	}{
		{
			name:       "complete",
			craft:      "Engineering",
			product:    "VALORANT",
			office:     "Los Angeles",
			summary:    "Engineering · VALORANT · Los Angeles",
			categories: []string{"Engineering", "VALORANT", "Los Angeles"},
		},
		{
			name:       "empty and repeated fields",
			craft:      "Engineering",
			office:     " Engineering ",
			summary:    "Engineering",
			categories: []string{"Engineering"},
		},
		{name: "missing metadata"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			job := riotgames.JobsEntry{
				Title:    "Developer",
				URL:      "https://www.riotgames.com/en/j/123",
				Craft:    riotgames.JobsCraftEntry{Name: tt.craft},
				Products: tt.product,
				Office:   riotgames.JobsOfficeEntry{Name: tt.office},
			}

			entry := riotgamesJobsEntryToFeedEntry(job)
			if entry.Title != job.Title || entry.Link != job.URL {
				t.Errorf("entry identity changed: %+v", entry)
			}

			if entry.Summary != tt.summary || !slices.Equal(entry.Categories, tt.categories) {
				t.Errorf("summary = %q, categories = %q; want %q, %q", entry.Summary, entry.Categories, tt.summary, tt.categories)
			}
		})
	}
}
