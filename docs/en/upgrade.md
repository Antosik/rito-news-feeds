# One-time feed refresh

After upgrading to the version that adds job descriptions, updates status source links, and fixes JSON Feed entries without summaries, check the following feeds:

- All [Riot Games Jobs](riot-games/jobs.md), [VALORANT Status](valorant/server-status.md), and [Wild Rift Status](wild-rift/server-status.md) locales.
- Affected [League of Legends Status](league-of-legends/server-status.md), [League of Legends Esports](league-of-legends/esports.md), and [VALORANT Esports](valorant/esports.md) locales.

If raw JSON is unchanged, a scheduled run can skip the refresh. Invoke each affected Lambda with `{"force":true}` for all its locales or with `{"force":true,"locales":["en-us"]}` for specific locales, using the codes in the corresponding guide. Verify the job descriptions, status source links, and JSON Feed entries that previously had no summary.
