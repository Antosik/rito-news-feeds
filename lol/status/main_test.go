package main

import (
	"context"
	"errors"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Antosik/rito-news-feeds/internal"
	"github.com/Antosik/rito-news/lol"
)

type statusStore struct {
	files       map[string]internal.FeedFile
	downloadErr error
	failedPath  string
}

func (store *statusStore) DownloadFile(_ context.Context, path string) (internal.FeedFile, error) {
	if path == store.failedPath {
		return internal.FeedFile{}, store.downloadErr
	}

	file, ok := store.files[path]
	if !ok {
		return internal.FeedFile{}, fs.ErrNotExist
	}

	return file, nil
}

func (store *statusStore) UploadFile(_ context.Context, file internal.FeedFile) error {
	store.files[file.Name] = file

	return nil
}

func TestProcessContinuesAfterUnchangedLocaleAndErrors(t *testing.T) {
	t.Parallel()

	const (
		firstPath     = "lol/en-gb/status.euw.json"
		unchangedPath = "lol/de-de/status.euw.json"
		failedPath    = "lol/it-it/status.euw.json"
		lastPath      = "lol/es-es/status.euw.json"
	)
	entries := []lol.StatusEntry{{UID: "1", Title: "Maintenance", URL: "https://example.com/1", Date: time.Now()}}
	unchanged, err := internal.GenerateRawFile(entries, unchangedPath)
	if err != nil {
		t.Fatal(err)
	}
	last, err := internal.GenerateRawFile(entries, lastPath)
	if err != nil {
		t.Fatal(err)
	}

	downloadErr := errors.New("download failed")
	store := &statusStore{
		files:       map[string]internal.FeedFile{unchangedPath: unchanged, lastPath: last},
		downloadErr: downloadErr,
		failedPath:  failedPath,
	}
	selected := []string{"en_GB", "de_DE", "fr_FR", "it_IT", "es_ES"}
	calls := 0
	fetch := func(locales []string) (map[string][]lol.StatusEntry, error) {
		calls++
		if !slices.Equal(locales, selected) {
			t.Fatalf("fetch locales = %v, want %v", locales, selected)
		}

		return map[string][]lol.StatusEntry{
			"en_GB": entries,
			"de_DE": entries,
			"it_IT": entries,
			"es_ES": nil,
		}, nil
	}

	pub := internal.Publisher{Store: store, Domain: "example.com"}
	param := statusParameters{ID: "euw1", Region: "euw"}
	titles := map[string]string{"en_US": "League of Legends - Service Status"}
	err = process(context.Background(), pub, param, selected, titles, fetch)
	if calls != 1 {
		t.Errorf("fetch called %d times, want 1", calls)
	}
	if !errors.Is(err, downloadErr) || !strings.Contains(err.Error(), "lol/fr-fr/status.euw") || !strings.Contains(err.Error(), failedPath) {
		t.Errorf("process error = %v, want region and both locale failures", err)
	}

	for _, path := range []string{firstPath, "lol/es-es/status.euw.atom"} {
		if _, ok := store.files[path]; !ok {
			t.Errorf("expected upload %q", path)
		}
	}
	for _, path := range []string{"lol/de-de/status.euw.atom", "lol/fr-fr/status.euw.json", failedPath} {
		if _, ok := store.files[path]; ok {
			t.Errorf("unexpected upload %q", path)
		}
	}
}
