package internal

import (
	"context"
	"errors"
	"fmt"
	"path"
)

func PublishStatuses[T any](
	ctx context.Context,
	pub Publisher,
	game, region string,
	locales []string,
	items map[string][]T,
	build func(string, []T) Feed,
) error {
	var failures []error
	for _, locale := range locales {
		key := FormatFilePath(path.Join(game, locale, "status."+region))

		// An empty list clears resolved incidents. A missing locale gives us no update.
		entries, ok := items[locale]
		if !ok {
			failures = append(failures, fmt.Errorf("%s: missing status results", key))
			continue
		}

		err := Publish(ctx, pub, key, entries, Status, func() Feed {
			return build(locale, entries)
		})
		if err != nil {
			failures = append(failures, err)
		}
	}

	return errors.Join(failures...)
}
