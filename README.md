# disco

A small Go CLI that reads a CSV file of albums and syncs them to your Discogs
account — adding entries to your **collection** (`have`) or **wantlist**
(`want`).

Sync is **additive only**: items present in the CSV but missing from Discogs
are added; items removed from the CSV are not removed from Discogs.

## Requirements

- Go 1.22+ (built and tested on 1.26)
- A Discogs personal access token from
  [discogs.com/settings/developers](https://www.discogs.com/settings/developers)

## Install

Install to `$GOPATH/bin` (usually `~/go/bin`) so you can run `disco` from
anywhere:

```sh
git clone https://github.com/nshern/disco
cd disco
go install
```

Or just build a local binary in the project directory:

```sh
go build
./disco -file example.csv -dry-run
```

Make sure `$(go env GOPATH)/bin` is on your `$PATH` if you used `go install`.

## Configure

The token can be provided three ways. They are checked in this order
(highest priority first):

1. `-token` command-line flag
2. `DISCOGS_TOKEN` shell environment variable
3. `DISCOGS_TOKEN` in a `.env` file in the working directory

For local use, copy the example and fill in your token:

```sh
cp .env.example .env
# edit .env and set DISCOGS_TOKEN=...
```

`.env` is gitignored. A missing `.env` is not an error — the tool falls
through to the shell env, then to `-token`.

## CSV format

A header row is required. Column order is flexible — columns are matched
by name (case-insensitive). Recognized columns:

| column       | type   | required | description                                                       |
| ------------ | ------ | -------- | ----------------------------------------------------------------- |
| `status`     | string | yes      | `have` (add to collection) or `want` (add to wantlist)            |
| `release_id` | int    | yes      | Discogs release ID — the numeric ID in a Discogs release URL      |
| `notes`      | string | no       | Free-text notes; attached to the wantlist item when `status=want` |
| `folder_id`  | int    | no       | Collection folder ID; defaults to `1` (Uncategorized)             |

Lines beginning with `#` are treated as comments. Blank lines are skipped.
Use quotes around fields that contain commas (`"comma, in notes"`).

Example (`example.csv`):

```csv
status,release_id,notes,folder_id
have,249504,Nevermind,
have,1873880,,1
want,7896224,original press,
want,4626268,,
```

To find a `release_id`, open any release page on discogs.com — the URL ends
with `/release/<release_id>-<slug>`.

## Usage

```sh
# Preview what would be added without making changes
disco -file example.csv -dry-run

# Apply the sync
disco -file example.csv

# Override the User-Agent (Discogs requires a descriptive one)
disco -file example.csv -user-agent "my-app/1.0 +https://example.com"
```

Flags:

| flag          | description                                              |
| ------------- | -------------------------------------------------------- |
| `-file`       | Path to the CSV file (required)                          |
| `-token`      | Personal access token; falls back to `DISCOGS_TOKEN` env |
| `-dry-run`    | Print planned actions, make no changes                   |
| `-user-agent` | Override the default User-Agent                          |

The command prints per-entry actions and a summary:

```
loaded 4 entries from example.csv
authenticated as your_username
fetching existing wantlist for your_username...
  12 items in wantlist
fetching existing collection for your_username...
  248 items in collection
  + collection 249504
  + want 7896224

summary:
  wantlist:   +1  skipped 1  failed 0
  collection: +1  skipped 1  failed 0
```

Exit code is non-zero if any add operation fails.

## Behavior details

- **Deduplication.** Before adding, the tool fetches your full wantlist and
  collection (folder 0, the all-folders alias). Items already present are
  skipped.
- **Want vs. have conflict.** If a `want` entry's release is already in your
  collection, it is skipped — adding to the wantlist would be redundant.
- **Rate limiting.** Discogs allows 60 requests/minute for authenticated
  users. The client honors `Retry-After` on `429` responses and retries up
  to 5 times before failing.
- **Idempotent.** Running the same file twice is safe — the second run
  becomes a no-op against Discogs.

## Limitations

- Identifies releases by Discogs `release_id` only. No artist/title search
  fallback.
- Does not delete items from Discogs that are absent from the CSV.
- Wantlist `notes` are written on add but not updated if the item already
  exists.
- For `have` entries, only the _first_ folder placement is created. If the
  same `release_id` already exists in any folder, it is not added again
  (Discogs allows multiple instances; this tool treats one per release as
  sufficient).
