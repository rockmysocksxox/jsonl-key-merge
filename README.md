# jsonl-key-merge

`jmerge` merges newline-delimited JSON shards by key. It keeps the record with the newest timestamp for each key; ties retain the first record in filename-sorted scan order. The utility is intended for assembling RPC endpoint inventories from partitioned JSONL exports.

## Quick start

```sh
go install github.com/rockmysocksxox/jsonl-key-merge@latest
jmerge parts/*.jsonl --key id --time-field updated_at
```

Records must be JSON objects. Blank lines are ignored. A record without the timestamp field ranks below any record with a timestamp.

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--key` | `id` | Field used as the merge key. Scalar values only. |
| `--time-field` | `updated_at` | Timestamp field. RFC3339 strings or Unix seconds. |
| `--stats` | `false` | Write merge counters to stderr. |
| `--help` | | Print usage and exit. |

Exit status is `0` on success and `1` on malformed input, an unreadable shard, or a usage error.

## Input

`parts/a.jsonl`

```json
{"id":"rpc-01","updated_at":"2025-01-02T03:04:05Z","url":"https://rpc-a.local"}
{"id":"rpc-02","updated_at":"2025-01-02T03:04:05Z","url":"https://rpc-b.local"}
```

`parts/b.jsonl`

```json
{"id":"rpc-01","updated_at":"2025-01-03T00:00:00Z","url":"https://rpc-a2.local"}
```

## Output

```json
{"id":"rpc-01","updated_at":"2025-01-03T00:00:00Z","url":"https://rpc-a2.local"}
{"id":"rpc-02","updated_at":"2025-01-02T03:04:05Z","url":"https://rpc-b.local"}
```

Output records are ordered by normalized key. Original JSON object text is preserved, including field order and whitespace within each record.

## Development

```sh
go test ./...
```

Table tests cover timestamp parsing, key normalization, duplicate resolution, missing timestamps, and malformed input. The implementation uses only the Go standard library.
