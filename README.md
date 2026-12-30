# rito-news-feeds
[![Build status](https://img.shields.io/github/actions/workflow/status/Antosik/rito-news-feeds/lint.yml)](https://github.com/Antosik/rito-news-feeds/actions/workflow/lint.yml)

This service publishes Atom, JSON Feed, RSS, and raw JSON from official Riot Games news, esports, server status, and job listing sources.

See the [feed catalog](docs/en/README.md) for URLs, supported locales, and usage examples.

## Lambda invocations

Pass a JSON object for manual invocations. Older callers that send an empty payload or `null` should send `{}`. Scheduled EventBridge events still run normal updates.

- `{}` runs a normal update.
- `{"force":true}` regenerates all feeds for the invoked function.
- `{"force":true,"locales":["en-us","de-de"]}` regenerates only the selected locale feeds for that function.

Locale filters ignore case, treat `_` and `-` as equivalent, and ignore duplicates. Empty filters, unknown locales, and filters without `force: true` are rejected. Force mode bypasses change detection; validation and publishing safeguards still apply.

For server status, a locale filter selects every configured region that supports that locale. A failed feed leaves the invocation in error after the other feeds finish.

See [Operations](docs/en/operations.md) for SAM settings and feed recovery, and [One-time feed refresh](docs/en/upgrade.md) for the upgrade procedure.

## Attribution
This service isn't developed by Riot Games and doesn't reflect the views or opinions of Riot Games or anyone officially involved in producing or managing League of Legends, Legends of Runeterra, Teamfight Tactics, VALORANT, or Wild Rift. League of Legends, Legends of Runeterra, Teamfight Tactics, VALORANT, Wild Rift and Riot Games are trademarks or registered trademarks of Riot Games, Inc. League of Legends, Legends of Runeterra, Teamfight Tactics, VALORANT, Wild Rift (c) Riot Games, Inc.
