package internal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"strings"
	"time"
)

func setJobDates(ctx context.Context, store Store, path string, feed *Feed, previous map[string]bool, now time.Time) error {
	if now.IsZero() {
		return errors.New("missing job publication time")
	}

	filename := path + ".jsonfeed"
	file, err := store.DownloadFile(ctx, filename)
	if err != nil && (len(previous) > 0 || !errors.Is(err, fs.ErrNotExist)) {
		return fmt.Errorf("download job publication history %q: %w", filename, err)
	}

	var dates map[string]time.Time
	if err == nil {
		dates, err = parseJobDates(file.Buffer)
		if err != nil {
			return fmt.Errorf("read job publication history %q: %w", filename, err)
		}
	}

	// JSON Feed may already contain new jobs if the previous raw upload failed.
	// Reuse those dates and never invent a date for a job present in raw JSON.
	for i := range feed.Items {
		entry := &feed.Items[i]
		date, found := dates[entry.Link]
		if !found {
			if previous[entry.Link] {
				return fmt.Errorf("%s: missing publication date for existing job %q", filename, entry.Link)
			}

			date = now
		}

		entry.CreatedAt = date
		entry.UpdatedAt = date
	}

	return nil
}

func parseJobDates(data []byte) (map[string]time.Time, error) {
	var history JSONFeed
	if err := json.Unmarshal(data, &history); err != nil {
		return nil, fmt.Errorf("decode JSON Feed: %w", err)
	}

	if history.Items == nil {
		return nil, errors.New("missing items array")
	}

	dates := make(map[string]time.Time, len(history.Items))
	for i, item := range history.Items {
		id, err := url.Parse(item.ID)
		if err != nil || id.Hostname() == "" ||
			(id.Scheme != "https" && id.Scheme != "http") || strings.Contains(item.ID, " ") ||
			(item.URL != "" && item.URL != item.ID) {
			return nil, fmt.Errorf("items[%d]: invalid job ID %q", i, item.ID)
		}

		date, err := time.Parse(time.RFC3339, item.Published)
		if err != nil {
			return nil, fmt.Errorf("items[%d] job %q: invalid date_published: %w", i, item.ID, err)
		}

		if date.IsZero() {
			return nil, fmt.Errorf("items[%d] job %q: zero date_published", i, item.ID)
		}
		if other, exists := dates[item.ID]; exists && !other.Equal(date) {
			return nil, fmt.Errorf("items[%d]: conflicting dates for job %q", i, item.ID)
		}

		dates[item.ID] = date
	}

	return dates, nil
}
