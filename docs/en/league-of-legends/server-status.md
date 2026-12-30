# League of Legends Server status

Feeds contain updates from the [League of Legends server status page](https://status.riotgames.com/lol).

## File URL

```
https://data.rito.news/lol/{locale}/status.{server}.{extension}
```

### Available servers and locales

All servers support English (US) (`en-us`).

| Server | Additional locales |
| --- | --- |
| Brazil (`br`) | `pt-br` |
| EU Nordic & East (`eune`) | `en-gb`, `cs-cz`, `el-gr`, `hu-hu`, `pl-pl`, `ro-ro` |
| EU West (`euw`) | `en-gb`, `de-de`, `es-es`, `fr-fr`, `it-it` |
| Japan (`jp`) | `ja-jp` |
| Korea (`kr`) | `ko-kr` |
| Latin America North (`lan`) | `es-mx` |
| Latin America South (`las`) | `es-ar` |
| Middle East (`me`) | `ar-ae` |
| North America (`na`) | — |
| Oceania (`oce`) | `en-au` |
| Philippines (`ph`, legacy Southeast Asia alias) | `en-ph` |
| Russia (`ru`) | `ru-ru` |
| Southeast Asia (`sg`) | `en-sg`, `id-id`, `th-th`, `zh-my` |
| Taiwan, Hong Kong, and Macao (`tw`) | `zh-tw` |
| Thailand (`th`, legacy Southeast Asia alias) | `th-th` |
| Turkey (`tr`) | `tr-tr` |
| Vietnam (`vn`) | `vi-vn` |
| Public Beta Environment (`pbe`) | `cs-cz`, `de-de`, `el-gr`, `es-mx`, `es-es`, `fr-fr`, `hu-hu`, `it-it`, `ja-jp`, `ko-kr`, `pl-pl`, `pt-br`, `ro-ro`, `ru-ru`, `tr-tr` |

### Available extensions
- RSS (`.rss`)
- Atom (`.atom`)
- JSONFeed (`.jsonfeed`)
- Raw data (`.json`)

### Examples
- RSS for NA server status messages - https://data.rito.news/lol/en-us/status.na.rss
- Raw server status data for Korean server - https://data.rito.news/lol/ko-kr/status.kr.json
