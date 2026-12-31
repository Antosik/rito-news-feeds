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

const articlesCount = 100

func handler(ctx context.Context, event internal.Event) error {
	params, err := getNewsParameters()
	if err != nil {
		return fmt.Errorf("riotgames news: %w", err)
	}

	return internal.RunLocales(ctx, event, params, func(p newsParameters) string { return p.Locale }, process)
}

func process(ctx context.Context, pub internal.Publisher, param newsParameters) error {
	client := riotgames.NewsClient{Locale: strings.ToLower(param.Locale), HTTPClient: pub.Riot}
	entries, err := client.GetItems(articlesCount)
	if err != nil {
		return fmt.Errorf("riotgames news %s: can't get items: %w", param.Locale, err)
	}

	path := internal.FormatFilePath(filepath.Join("riotgames", param.Locale, "news"))

	return internal.Publish(ctx, pub, path, entries, internal.Articles, func() internal.Feed {
		return createRiotGamesNewsFeed(param, entries)
	})
}

func main() {
	lambda.Start(handler)
}
