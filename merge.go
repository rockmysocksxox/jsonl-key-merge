package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

type mergeStats struct {
	Shards      int
	Records     int
	Duplicates  int
	MissingTime int
}

type candidate struct {
	key     string
	raw     json.RawMessage
	ts      time.Time
	hasTime bool
	source  string
	line    int
}

func mergeFiles(paths []string, keyField, timeField string) ([]json.RawMessage, mergeStats, error) {
	if len(paths) == 0 {
		return nil, mergeStats{}, errors.New("no input files")
	}
	if keyField == "" {
		return nil, mergeStats{}, errors.New("empty key field")
	}
	if timeField == "" {
		return nil, mergeStats{}, errors.New("empty time field")
	}
	byKey := make(map[string]candidate)
	var stats mergeStats
	for _, path := range paths {
		if err := readShard(path, keyField, timeField, byKey, &stats); err != nil {
			return nil, stats, err
		}
		stats.Shards++
	}
	keys := make([]string, 0, len(byKey))
	for key := range byKey {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	out := make([]json.RawMessage, 0, len(keys))
	for _, key := range keys {
		out = append(out, byKey[key].raw)
	}
	stats.Duplicates = stats.Records - len(byKey)
	return out, stats, nil
}

func readShard(path, keyField, timeField string, byKey map[string]candidate, stats *mergeStats) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		stats.Records++
		var obj map[string]json.RawMessage
		if err := json.Unmarshal([]byte(line), &obj); err != nil {
			return fmt.Errorf("%s:%d: %w", path, lineNo, err)
		}
		rawKey, ok := obj[keyField]
		if !ok {
			return fmt.Errorf("%s:%d: missing key field %q", path, lineNo, keyField)
		}
		key, err := normalizeKey(rawKey)
		if err != nil {
			return fmt.Errorf("%s:%d: key %q: %w", path, lineNo, keyField, err)
		}
		var ts time.Time
		hasTime := false
		if rawTime, ok := obj[timeField]; ok {
			parsed, ok, err := parseTimestamp(rawTime)
			if err != nil {
				return fmt.Errorf("%s:%d: time %q: %w", path, lineNo, timeField, err)
			}
			if ok {
				ts = parsed
				hasTime = true
			}
		}
		if !hasTime {
			stats.MissingTime++
		}
		current, exists := byKey[key]
		next := candidate{key: key, raw: json.RawMessage(append([]byte(nil), line...)), ts: ts, hasTime: hasTime, source: path, line: lineNo}
		if !exists || newer(next, current) {
			byKey[key] = next
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

func newer(next, current candidate) bool {
	if next.hasTime != current.hasTime {
		return next.hasTime
	}
	if !next.hasTime {
		return false
	}
	return next.ts.After(current.ts)
}

func normalizeKey(raw json.RawMessage) (string, error) {
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", err
	}
	switch typed := value.(type) {
	case string:
		return typed, nil
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64), nil
	case bool:
		return strconv.FormatBool(typed), nil
	case nil:
		return "", errors.New("null key")
	default:
		return "", errors.New("key must be a scalar")
	}
}

func parseTimestamp(raw json.RawMessage) (time.Time, bool, error) {
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return time.Time{}, false, err
	}
	switch typed := value.(type) {
	case string:
		if typed == "" {
			return time.Time{}, false, nil
		}
		for _, layout := range []string{time.RFC3339Nano, time.RFC3339} {
			if parsed, err := time.Parse(layout, typed); err == nil {
				return parsed, true, nil
			}
		}
		return time.Time{}, false, fmt.Errorf("unsupported timestamp %q", typed)
	case float64:
		seconds, fraction := math.Modf(typed)
		return time.Unix(int64(seconds), int64(fraction*1e9)).UTC(), true, nil
	case nil:
		return time.Time{}, false, nil
	default:
		return time.Time{}, false, errors.New("timestamp must be a string or number")
	}
}
