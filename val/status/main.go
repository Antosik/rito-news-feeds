package main

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"github.com/Antosik/rito-news-feeds/internal"
	"github.com/Antosik/rito-news/val"
	"github.com/aws/aws-lambda-go/lambda"
)

func handler(ctx context.Context, event internal.Event) error {
	params, err := getStatusParameters()
	if err != nil {
		return err
	}

	titles, err := getStatusLocales()
	if err != nil {
		return err
	}

	locales := slices.Sorted(maps.Keys(titles))

	return internal.Run(ctx, event, params, func(statusParameters) []string {
		return locales
	}, func(ctx context.Context, pub internal.Publisher, param statusParameters, selected []string) error {
		return process(ctx, pub, param, selected, titles)
	})
}

func process(
	ctx context.Context,
	pub internal.Publisher,
	param statusParameters,
	selected []string,
	titles map[string]string,
) error {
	client := val.StatusClient{Region: param.ID, HTTPClient: pub.Riot}
	items, err := client.GetItemsForLocales(selected)
	if err != nil {
		return fmt.Errorf("val status %s: %w", param.ID, err)
	}

	return internal.PublishStatuses(
		ctx, pub, "val", param.ID, selected, items,
		func(locale string, entries []val.StatusEntry) internal.Feed {
			return createValStatusFeed(param.ID, locale, titles, entries)
		},
	)
}

func main() {
	lambda.Start(handler)
}
