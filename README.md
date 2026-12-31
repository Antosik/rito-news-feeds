# rito-news-feeds
[![Build status](https://img.shields.io/github/actions/workflow/status/Antosik/rito-news-feeds/lint.yml)](https://github.com/Antosik/rito-news-feeds/actions/workflow/lint.yml)

## Description

Follow news, esports, server status updates, and job openings from official Riot Games sources.

## How to use

- **Feed readers:** Copy an RSS, Atom, or JSON Feed link below and paste it into your favourite reader, such as [Feedly](https://feedly.com), [NewsBlur](https://www.newsblur.com/), or [Inoreader](https://www.inoreader.com/).
- **Automation:** Use an RSS link to trigger a workflow in [Zapier](https://zapier.com/apps/rss/integrations), [Make](https://www.make.com/en/integrations/rss), or [IFTTT](https://ifttt.com/feed).
- **Applications:** Fetch the raw JSON URL to get an array of entries.

## Supported Services

The direct links are in English. Open a feed guide for other languages and server regions.

| Service | Feed guide | Direct links |
| --- | --- | --- |
| League of Legends | [News](docs/en/league-of-legends/news.md) | [RSS](https://data.rito.news/lol/en-us/news.rss) · [Atom](https://data.rito.news/lol/en-us/news.atom) · [JSON Feed](https://data.rito.news/lol/en-us/news.jsonfeed) · [Raw JSON](https://data.rito.news/lol/en-us/news.json) |
| League of Legends | [Esports](docs/en/league-of-legends/esports.md) | [RSS](https://data.rito.news/lol/en-us/esports.rss) · [Atom](https://data.rito.news/lol/en-us/esports.atom) · [JSON Feed](https://data.rito.news/lol/en-us/esports.jsonfeed) · [Raw JSON](https://data.rito.news/lol/en-us/esports.json) |
| League of Legends | [Server status](docs/en/league-of-legends/server-status.md) (NA) | [RSS](https://data.rito.news/lol/en-us/status.na.rss) · [Atom](https://data.rito.news/lol/en-us/status.na.atom) · [JSON Feed](https://data.rito.news/lol/en-us/status.na.jsonfeed) · [Raw JSON](https://data.rito.news/lol/en-us/status.na.json) |
| Legends of Runeterra | [News](docs/en/legends-of-runeterra/news.md) | [RSS](https://data.rito.news/lor/en-us/news.rss) · [Atom](https://data.rito.news/lor/en-us/news.atom) · [JSON Feed](https://data.rito.news/lor/en-us/news.jsonfeed) · [Raw JSON](https://data.rito.news/lor/en-us/news.json) |
| Legends of Runeterra | [Server status](docs/en/legends-of-runeterra/server-status.md) (Americas) | [RSS](https://data.rito.news/lor/en-us/status.americas.rss) · [Atom](https://data.rito.news/lor/en-us/status.americas.atom) · [JSON Feed](https://data.rito.news/lor/en-us/status.americas.jsonfeed) · [Raw JSON](https://data.rito.news/lor/en-us/status.americas.json) |
| Riot Games | [News](docs/en/riot-games/news.md) | [RSS](https://data.rito.news/riotgames/en/news.rss) · [Atom](https://data.rito.news/riotgames/en/news.atom) · [JSON Feed](https://data.rito.news/riotgames/en/news.jsonfeed) · [Raw JSON](https://data.rito.news/riotgames/en/news.json) |
| Riot Games | [Jobs](docs/en/riot-games/jobs.md) | [RSS](https://data.rito.news/riotgames/en/jobs.rss) · [Atom](https://data.rito.news/riotgames/en/jobs.atom) · [JSON Feed](https://data.rito.news/riotgames/en/jobs.jsonfeed) · [Raw JSON](https://data.rito.news/riotgames/en/jobs.json) |
| Teamfight Tactics | [News](docs/en/teamfight-tactics/news.md) | [RSS](https://data.rito.news/tft/en-us/news.rss) · [Atom](https://data.rito.news/tft/en-us/news.atom) · [JSON Feed](https://data.rito.news/tft/en-us/news.jsonfeed) · [Raw JSON](https://data.rito.news/tft/en-us/news.json) |
| VALORANT | [News](docs/en/valorant/news.md) | [RSS](https://data.rito.news/val/en-us/news.rss) · [Atom](https://data.rito.news/val/en-us/news.atom) · [JSON Feed](https://data.rito.news/val/en-us/news.jsonfeed) · [Raw JSON](https://data.rito.news/val/en-us/news.json) |
| VALORANT | [Esports](docs/en/valorant/esports.md) | [RSS](https://data.rito.news/val/en-us/esports.rss) · [Atom](https://data.rito.news/val/en-us/esports.atom) · [JSON Feed](https://data.rito.news/val/en-us/esports.jsonfeed) · [Raw JSON](https://data.rito.news/val/en-us/esports.json) |
| VALORANT | [Server status](docs/en/valorant/server-status.md) (NA) | [RSS](https://data.rito.news/val/en-us/status.na.rss) · [Atom](https://data.rito.news/val/en-us/status.na.atom) · [JSON Feed](https://data.rito.news/val/en-us/status.na.jsonfeed) · [Raw JSON](https://data.rito.news/val/en-us/status.na.json) |
| Wild Rift | [News](docs/en/wild-rift/news.md) | [RSS](https://data.rito.news/wr/en-us/news.rss) · [Atom](https://data.rito.news/wr/en-us/news.atom) · [JSON Feed](https://data.rito.news/wr/en-us/news.jsonfeed) · [Raw JSON](https://data.rito.news/wr/en-us/news.json) |
| Wild Rift | [Server status](docs/en/wild-rift/server-status.md) (NA) | [RSS](https://data.rito.news/wr/en-us/status.na.rss) · [Atom](https://data.rito.news/wr/en-us/status.na.atom) · [JSON Feed](https://data.rito.news/wr/en-us/status.na.jsonfeed) · [Raw JSON](https://data.rito.news/wr/en-us/status.na.json) |

## Attribution
This service isn't developed by Riot Games and doesn't reflect the views or opinions of Riot Games or anyone officially involved in producing or managing League of Legends, Legends of Runeterra, Teamfight Tactics, VALORANT, or Wild Rift. League of Legends, Legends of Runeterra, Teamfight Tactics, VALORANT, Wild Rift and Riot Games are trademarks or registered trademarks of Riot Games, Inc. League of Legends, Legends of Runeterra, Teamfight Tactics, VALORANT, Wild Rift (c) Riot Games, Inc.
