# Operations

## SAM settings

The SAM `TTL` parameter defaults to `10` minutes. It sets both the RSS `<ttl>` hint for readers and the EventBridge schedule. CloudFront has separate cache settings.

`make build` and `make local` accept a local `TTL` override. `make deploy-init` and `make deploy` require `STAGE`, a corresponding `<stage>.env` file, and values for `DOMAIN_NAME`, `BUCKET_NAME`, and `DISTRIBUTION_ID`. They omit the local `TTL` override.

## Repair a partial publication

The generator uploads Atom, RSS, and JSON Feed before raw JSON. Each S3 object is updated separately. If a publication fails and raw JSON already matches the source, a normal retry can skip the affected feed. Invoke the affected Lambda with `{"force":true,"locales":["en-us"]}`, substituting the affected locale codes. Use the same approach for metadata changes that leave raw JSON unchanged. See [Lambda invocations](../../README.md#lambda-invocations) for the payload rules.

## Restore Riot Games Jobs history

Jobs keep their publication dates in the previous `.jsonfeed` for each locale. If the JSON Feed upload succeeds but the raw JSON upload fails, a job removed from the JSON Feed may reappear on the next run while still present in the old raw JSON. An existing job with no recoverable publication date blocks that feed, even in force mode.

1. Find the affected locale and job URL in the invocation error. Locate the corresponding `riotgames/{locale}/jobs.jsonfeed` in the stage bucket.
2. Recover the affected items from a saved JSON Feed for that locale. Restore the missing items in the current `items` array, preserving their job URL as `id` and their original RFC 3339 `date_published`. If `url` is present, it must match `id`. Keep the dates of other existing jobs intact.
3. Upload the repaired `.jsonfeed` to the same S3 key, then invoke the Jobs Lambda with `{"force":true,"locales":["en"]}`, substituting the affected locales. Check that the generated feeds retain the original dates.
