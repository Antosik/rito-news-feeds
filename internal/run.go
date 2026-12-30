package internal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"
)

type Event struct {
	Force   bool     `json:"force"`
	Locales []string `json:"locales,omitempty"`
}

// Only scheduled runs may carry extra fields. A misspelled filter must never force all locales.
func (e *Event) UnmarshalJSON(data []byte) error {
	var fields map[string]any
	if err := json.Unmarshal(data, &fields); err != nil {
		return fmt.Errorf("decode event: %w", err)
	}
	if fields == nil {
		return errors.New("expected a feed event object")
	}

	scheduled := fields["source"] == "aws.events" && fields["detail-type"] == "Scheduled Event" && fields["force"] != true

	var input Event
	for key, value := range fields {
		switch key {
		case "force":
			force, ok := value.(bool)
			if !ok {
				return errors.New("force must be a boolean")
			}
			input.Force = force
		case "locales":
			locales, err := decodeLocales(value)
			if err != nil {
				return err
			}
			input.Locales = locales
		default:
			if !scheduled {
				return fmt.Errorf("unknown feed option %q", key)
			}
		}
	}

	*e = input

	return nil
}

func decodeLocales(value any) ([]string, error) {
	list, ok := value.([]any)
	if !ok {
		return nil, errors.New("locales must be an array")
	}

	locales := make([]string, len(list))
	for i, value := range list {
		locale, ok := value.(string)
		if !ok {
			return nil, fmt.Errorf("locales[%d] must be a string", i)
		}
		locales[i] = locale
	}

	return locales, nil
}

type Publisher struct {
	Store  Store
	Domain string
	Force  bool
	Riot   *http.Client

	startedAt time.Time
}

func selectLocales[P any](event Event, params []P, locales func(P) []string) ([][]string, error) {
	if len(params) == 0 {
		return nil, errors.New("no feed parameters")
	}
	if event.Locales != nil && (!event.Force || len(event.Locales) == 0) {
		return nil, errors.New("locale filter requires force and at least one locale")
	}

	wanted := make(map[string]bool, len(event.Locales))
	for _, locale := range event.Locales {
		wanted[FormatFilePath(locale)] = false
	}

	selected := make([][]string, len(params))
	for i, param := range params {
		available := locales(param)
		if len(available) == 0 {
			return nil, fmt.Errorf("no locales for parameter %d", i)
		}

		for _, locale := range available {
			key := FormatFilePath(locale)
			if _, ok := wanted[key]; ok {
				wanted[key] = true
			} else if len(wanted) > 0 {
				continue
			}
			selected[i] = append(selected[i], locale)
		}
	}

	for locale, found := range wanted {
		if !found {
			return nil, fmt.Errorf("unknown locale %q", locale)
		}
	}

	return selected, nil
}

func RunLocales[P any](ctx context.Context, event Event, params []P, locale func(P) string,
	process func(context.Context, Publisher, P) error,
) error {
	return Run(ctx, event, params, func(p P) []string { return []string{locale(p)} },
		func(ctx context.Context, pub Publisher, param P, _ []string) error {
			return process(ctx, pub, param)
		})
}

func Run[P any](ctx context.Context, event Event, params []P, locales func(P) []string,
	process func(context.Context, Publisher, P, []string) error,
) error {
	selected, err := selectLocales(event, params, locales)
	if err != nil {
		return err
	}

	domain := os.Getenv("DOMAIN_NAME")
	if domain == "" {
		return errors.New("missing DOMAIN_NAME")
	}

	store, err := lambdaStore()
	if err != nil {
		return err
	}

	pub := Publisher{
		Store:     store,
		Domain:    domain,
		Force:     event.Force,
		Riot:      riotClient(ctx),
		startedAt: time.Now().UTC(),
	}

	const concurrency = 10

	slots := make(chan struct{}, concurrency)
	errs := make([]error, len(params))
	var wg sync.WaitGroup

dispatch:
	for i, param := range params {
		if len(selected[i]) == 0 {
			continue
		}

		select {
		case <-ctx.Done():
			break dispatch
		case slots <- struct{}{}:
		}

		wg.Go(func() {
			defer func() { <-slots }()

			if ctx.Err() == nil {
				errs[i] = process(ctx, pub, param, selected[i])
			}
		})
	}
	wg.Wait()

	return errors.Join(ctx.Err(), errors.Join(errs...))
}
