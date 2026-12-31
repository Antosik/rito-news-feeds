package main

import "testing"

func TestStatusFeedAlternate(t *testing.T) {
	t.Parallel()

	feed := createWrStatusFeed("sea", "en_GB", nil, nil)
	const alternate = "https://status.riotgames.com/wildrift?region=sea&locale=en_GB"
	if feed.Links.Alternate != alternate {
		t.Errorf("alternate = %q, want %q", feed.Links.Alternate, alternate)
	}
}
