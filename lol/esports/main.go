package main

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/Antosik/rito-news-feeds/internal"
	"github.com/Antosik/rito-news/lol"
	"github.com/aws/aws-lambda-go/lambda"
)

const articlesCount = 100

func handler(ctx context.Context, event internal.Event) error {
	params, err := getEsportsParameters()
	if err != nil {
		return fmt.Errorf("lol esports: %w", err)
	}

	return internal.RunLocales(ctx, event, params, func(p esportsParameters) string { return p.Locale }, process)
}

func process(ctx context.Context, pub internal.Publisher, param esportsParameters) error {
	client := lol.EsportsClient{Locale: strings.ToLower(param.Locale), HTTPClient: pub.Riot}
	entries, err := client.GetItems(articlesCount)
	if err != nil {
		return fmt.Errorf("lol esports %s: can't get items: %w", param.Locale, err)
	}

	path := internal.FormatFilePath(filepath.Join("lol", param.Locale, "esports"))

	return internal.Publish(ctx, pub, path, entries, internal.Articles, func() internal.Feed {
		return createLolEsportsFeed(param, entries)
	})
}

func main() {
	lambda.Start(handler)
}
