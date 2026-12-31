package main

import "testing"

func TestStatusFeedLocaleMetadata(t *testing.T) {
	t.Parallel()

	titles, err := getStatusLocales()
	if err != nil {
		t.Fatal(err)
	}
	regions, err := getStatusParameters()
	if err != nil {
		t.Fatal(err)
	}
	for _, region := range regions {
		for _, locale := range region.Locales {
			if titles[locale] == "" {
				t.Errorf("missing title for %s", locale)
			}
		}
	}

	localized := createLolStatusFeed("tw2", "zh_TW", titles, nil)
	if localized.Title != titles["zh_TW"] || localized.Language != "zh-TW" {
		t.Errorf("Taiwan title/language = %q/%q", localized.Title, localized.Language)
	}

	delete(titles, "id_ID")
	fallback := createLolStatusFeed("sg2", "id_ID", titles, nil)
	if fallback.Title != titles["en_US"] || fallback.Language != "id-ID" {
		t.Errorf("fallback title/language = %q/%q", fallback.Title, fallback.Language)
	}
	const alternate = "https://status.riotgames.com/lol?region=sg2&locale=id_ID"
	if fallback.Links.Alternate != alternate {
		t.Errorf("fallback alternate = %q, want %q", fallback.Links.Alternate, alternate)
	}
}
