package main

import (
	"context"
	"fmt"

	"github.com/Antosik/rito-news-feeds/internal"
	"github.com/Antosik/rito-news/lol"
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

	return internal.Run(ctx, event, params, func(param statusParameters) []string {
		return param.Locales
	}, func(ctx context.Context, pub internal.Publisher, param statusParameters, selected []string) error {
		client := lol.StatusClient{Region: param.ID, HTTPClient: pub.Riot}

		return process(ctx, pub, param, selected, titles, client.GetItemsForLocales)
	})
}

func process(
	ctx context.Context,
	pub internal.Publisher,
	param statusParameters,
	selected []string,
	titles map[string]string,
	fetch func([]string) (map[string][]lol.StatusEntry, error),
) error {
	items, err := fetch(selected)
	if err != nil {
		return fmt.Errorf("lol status %s: %w", param.ID, err)
	}

	return internal.PublishStatuses(
		ctx, pub, "lol", param.Region, selected, items,
		func(locale string, entries []lol.StatusEntry) internal.Feed {
			return createLolStatusFeed(param.ID, locale, titles, entries)
		},
	)
}

func main() {
	lambda.Start(handler)
}
