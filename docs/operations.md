# Operations

## SAM settings

The SAM `TTL` parameter defaults to `10` minutes. It sets both the RSS `<ttl>` hint for readers and the EventBridge schedule. CloudFront has separate cache settings.

`make build` and `make local` accept a local `TTL` override. `make deploy-init` and `make deploy` require `STAGE`, a corresponding `<stage>.env` file, and values for `DOMAIN_NAME`, `BUCKET_NAME`, and `DISTRIBUTION_ID`. They omit the local `TTL` override.

## Lambda invocations

Scheduled EventBridge events run normal updates. For manual invocations, pass a JSON object. Empty payloads and `null` are rejected.

- `{}` runs a normal update.
- `{"force":true}` regenerates all feeds for the invoked function.
- `{"force":true,"locales":["en-us","de-de"]}` regenerates only the selected locales. For server status, this includes every configured region that supports each locale.

Use the locale codes in the [feed catalog](en/README.md). Filters ignore case and duplicates and treat `_` and `-` as equivalent. Empty filters, unknown locales, and filters without `force: true` are rejected.

Force mode bypasses change detection. Validation and publishing safeguards still apply. If a feed fails, the invocation returns an error after the other feeds finish.

## Repair a partial publication

The generator uploads Atom, RSS, and JSON Feed before raw JSON. Each S3 object is updated separately. If a publication fails and raw JSON already matches the source, a normal retry can skip the affected feed. [Invoke the affected Lambda](#lambda-invocations) with `{"force":true,"locales":["en-us"]}`, substituting the affected locale codes. Use the same approach for metadata changes that leave raw JSON unchanged.

If raw JSON is missing and the source returns no news, esports articles, or jobs, the generator checks for existing Atom, RSS, and JSON Feed files. If any file exists, the generator leaves that feed untouched even with `force`. Retry when the source has entries again or restore the matching raw JSON from a backup. Empty status feeds can still clear resolved incidents.

## Restore Riot Games Jobs history

Jobs upload `.jsonfeed` first so retries can reuse the dates shown in Atom and RSS. If a later upload fails, a job removed from the JSON Feed may reappear on the next run while still present in the old raw JSON. An existing job with no recoverable publication date blocks that feed, even in force mode.

1. Find the affected locale and job URL in the invocation error. Locate the corresponding `riotgames/{locale}/jobs.jsonfeed` in the stage bucket.
2. Recover the affected items from a saved JSON Feed for that locale. Restore the missing items in the current `items` array, preserving their job URL as `id` and their original RFC 3339 `date_published`. If `url` is present, it must match `id`. Keep the dates of other existing jobs intact.
3. Upload the repaired `.jsonfeed` to the same S3 key, then invoke the Jobs Lambda with `{"force":true,"locales":["en"]}`, substituting the affected locales. Check that the generated feeds retain the original dates.
