package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeShard(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write shard: %v", err)
	}
	return path
}

func TestMergeFilesNewestWins(t *testing.T) {
	dir := t.TempDir()
	first := writeShard(t, dir, "a.jsonl", `{"id":"rpc-01","updated_at":"2025-01-02T03:04:05Z","url":"old"}
{"id":"rpc-02","updated_at":"2025-01-01T00:00:00Z","url":"only"}
`)
	second := writeShard(t, dir, "b.jsonl", `{"id":"rpc-01","updated_at":"2025-01-03T00:00:00Z","url":"new"}
`)
	records, stats, err := mergeFiles([]string{first, second}, "id", "updated_at")
	if err != nil {
		t.Fatalf("mergeFiles: %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("got %d records, want 2", len(records))
	}
	var got struct {
		ID  string `json:"id"`
		URL string `json:"url"`
	}
	if err := json.Unmarshal(records[0], &got); err != nil {
		t.Fatalf("unmarshal first record: %v", err)
	}
	if got.ID != "rpc-01" || got.URL != "new" {
		t.Fatalf("first record = %+v, want rpc-01/new", got)
	}
	if stats.Shards != 2 || stats.Records != 3 || stats.Duplicates != 1 {
		t.Fatalf("stats = %+v", stats)
	}
}

func TestMergeFilesMissingTimestamp(t *testing.T) {
	dir := t.TempDir()
	first := writeShard(t, dir, "a.jsonl", `{"id":"rpc-01","url":"untimed"}
`)
	second := writeShard(t, dir, "b.jsonl", `{"id":"rpc-01","updated_at":"2025-01-03T00:00:00Z","url":"timed"}
`)
	records, stats, err := mergeFiles([]string{first, second}, "id", "updated_at")
	if err != nil {
		t.Fatalf("mergeFiles: %v", err)
	}
	if stats.MissingTime != 1 {
		t.Fatalf("missing time count = %d, want 1", stats.MissingTime)
	}
	var got struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(records[0], &got); err != nil {
		t.Fatalf("unmarshal record: %v", err)
	}
	if got.URL != "timed" {
		t.Fatalf("url = %q, want timed", got.URL)
	}
}

func TestParseTimestampTable(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    time.Time
		wantOK  bool
		wantErr bool
	}{
		{name: "rfc3339", input: `"2025-01-02T03:04:05Z"`, want: time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC), wantOK: true},
		{name: "unix seconds", input: `1735787045`, want: time.Unix(1735787045, 0).UTC(), wantOK: true},
		{name: "null", input: `null`, wantOK: false},
		{name: "bad string", input: `"yesterday"`, wantErr: true},
		{name: "object", input: `{}`, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok, err := parseTimestamp(json.RawMessage(tc.input))
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("parseTimestamp: %v", err)
			}
			if ok != tc.wantOK {
				t.Fatalf("ok = %v, want %v", ok, tc.wantOK)
			}
			if ok && !got.Equal(tc.want) {
				t.Fatalf("time = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestNormalizeKeyTable(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "string", input: `"rpc-01"`, want: "rpc-01"},
		{name: "number", input: `42`, want: "42"},
		{name: "bool", input: `true`, want: "true"},
		{name: "null", input: `null`, wantErr: true},
		{name: "array", input: `[1,2]`, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizeKey(json.RawMessage(tc.input))
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("normalizeKey: %v", err)
			}
			if got != tc.want {
				t.Fatalf("key = %q, want %q", got, tc.want)
			}
		})
	}
}
