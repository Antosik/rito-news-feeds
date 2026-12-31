package main

import "testing"

func TestStatusFeedAlternate(t *testing.T) {
	t.Parallel()

	feed := createValStatusFeed("ap", "en_US", nil, nil)
	const alternate = "https://status.riotgames.com/valorant?region=ap&locale=en_US"
	if feed.Links.Alternate != alternate {
		t.Errorf("alternate = %q, want %q", feed.Links.Alternate, alternate)
	}
}
