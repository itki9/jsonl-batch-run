# jsonl-batch-run

A small batch runner I wrote while learning how Go handles goroutines and
bounded concurrency. It reads a JSONL file where every line is one job, then
runs the same command once per line, with the payload sent on stdin. The first
thing I used it for was pushing DNS records zone by zone.

## What it does

- Reads newline delimited JSON, one object per job (`id`, optional `payload`).
- Skips blank lines and falls back to `job-N` when `id` is missing.
- Runs the command after `--` once per job, capped by `--concurrency`.
- Sends the payload as a single JSON line on stdin.
- Prints one line per job plus an ok/failed tally, then exits 1 if anything failed.
- Ctrl-C cancels the context, so in-flight children get killed too.

## Usage

go run . jobs.jsonl --concurrency 4 -- ./reconcile.sh

Example `jobs.jsonl`:

{"id":"zone-a","payload":{"zone":"a.internal","type":"A"}}
{"id":"zone-b","payload":{"zone":"b.internal","type":"CNAME"}}

Sample output:

zone-a exit=0 duration=41ms
zone-b exit=0 duration=52ms
2 ok, 0 failed

The command just needs to read one JSON line from stdin, e.g. `read -r line`
in a shell script.

## Caveats

- The command is not shell-expanded, so pass a script path or wrap it in `sh -c`.
- Output order matches input order, but jobs finish in whatever order they like.
- No retries yet; a failed job only shows up in the failed count.
- Concurrency limits processes, not the size of each payload.

## Tests

go test ./...
