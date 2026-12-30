package internal

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"maps"
	"strings"
	"time"
)

type FeedKind int

const (
	Articles FeedKind = iota
	Status
	Jobs
)

type rawRecords struct {
	counts  map[string]int
	jobURLs map[string]bool
}

// Count full entries so edits and duplicate URLs matter, but ordering doesn't.
func records(data []byte, kind FeedKind) (rawRecords, error) {
	var items []map[string]any
	if err := json.Unmarshal(data, &items); err != nil {
		return rawRecords{}, fmt.Errorf("decode raw feed: %w", err)
	}
	if items == nil {
		return rawRecords{}, errors.New("expected a feed array")
	}

	result := rawRecords{counts: make(map[string]int, len(items))}
	if kind == Jobs {
		result.jobURLs = make(map[string]bool, len(items))
	}

	for i, item := range items {
		if err := normalizeRecord(item, kind); err != nil {
			return rawRecords{}, fmt.Errorf("entry %d: %w", i, err)
		}

		if kind == Jobs {
			link, _ := item["url"].(string)
			result.jobURLs[link] = true
		}

		record, err := json.Marshal(item)
		if err != nil {
			return rawRecords{}, fmt.Errorf("encode entry %d: %w", i, err)
		}
		result.counts[string(record)]++
	}

	return result, nil
}

func normalizeRecord(item map[string]any, kind FeedKind) error {
	for _, field := range []string{"uid", "url", "title"} {
		value, _ := item[field].(string)
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("missing %s", field)
		}
	}

	if kind != Jobs {
		value, _ := item["date"].(string)
		date, err := time.Parse(time.RFC3339Nano, value)
		if err != nil || date.IsZero() {
			return fmt.Errorf("invalid date %q", value)
		}
		item["date"] = date.UTC()
	}

	for _, field := range []string{"tags", "authors", "categories"} {
		if item[field] == nil {
			delete(item, field)
			continue
		}

		list, ok := item[field].([]any)
		if !ok {
			return fmt.Errorf("expected %s array", field)
		}
		if len(list) == 0 {
			delete(item, field)
		}
	}

	return nil
}

func Publish[T any](ctx context.Context, pub Publisher, path string, entries []T, kind FeedKind, build func() Feed) error {
	if entries == nil {
		entries = []T{}
	}

	raw, err := GenerateRawFile(entries, path+".json")
	if err != nil {
		return fmt.Errorf("generate %s.json: %w", path, err)
	}

	previous, err := pub.Store.DownloadFile(ctx, raw.Name)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("download %s: %w", raw.Name, err)
	}

	var old rawRecords
	if err == nil {
		if !pub.Force && bytes.Equal(previous.Buffer, raw.Buffer) {
			return nil
		}

		old, err = records(previous.Buffer, kind)
		if err != nil {
			return fmt.Errorf("previous %s: %w", raw.Name, err)
		}
	}

	current, err := records(raw.Buffer, kind)
	if err != nil {
		return fmt.Errorf("new %s: %w", raw.Name, err)
	}

	if kind != Status && len(entries) == 0 && len(old.counts) > 0 {
		return fmt.Errorf("refusing to empty %s", path)
	}
	if !pub.Force && old.counts != nil && maps.Equal(old.counts, current.counts) {
		return nil
	}

	feed := build()
	if kind == Jobs {
		if err := setJobDates(ctx, pub.Store, path, &feed, old.jobURLs, pub.startedAt); err != nil {
			return err
		}
	}

	files, errs := GenerateFeedFiles(feed, pub.Domain, path)
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("generate %s: %w", path, err)
	}

	// The next run uses raw JSON to decide if all formats are up to date.
	for _, file := range append(files, raw) {
		if err := pub.Store.UploadFile(ctx, file); err != nil {
			return fmt.Errorf("upload %s: %w", file.Name, err)
		}
	}

	log.Printf("Updated %s (%d entries)", path, len(entries))

	return nil
}
