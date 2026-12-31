package main

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/Antosik/rito-news-feeds/internal"
	"github.com/Antosik/rito-news/riotgames"
	"github.com/aws/aws-lambda-go/lambda"
)

func handler(ctx context.Context, event internal.Event) error {
	params, err := getJobsParameters()
	if err != nil {
		return fmt.Errorf("riotgames jobs: %w", err)
	}

	return internal.RunLocales(ctx, event, params, func(p jobsParameters) string { return p.Locale }, process)
}

func process(ctx context.Context, pub internal.Publisher, param jobsParameters) error {
	client := riotgames.JobsClient{Locale: strings.ToLower(param.Locale), HTTPClient: pub.Riot}
	entries, err := client.GetItems()
	if err != nil {
		return fmt.Errorf("riotgames jobs %s: can't get items: %w", param.Locale, err)
	}

	path := internal.FormatFilePath(filepath.Join("riotgames", param.Locale, "jobs"))
	return internal.Publish(ctx, pub, path, entries, internal.Jobs, func() internal.Feed {
		return createRiotGamesJobsFeed(param, entries)
	})
}

func main() {
	lambda.Start(handler)
}
