package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

type options struct {
	key       string
	timeField string
	stats     bool
	help      bool
	paths     []string
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "jmerge:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	opts, err := parseArgs(args)
	if err != nil {
		return err
	}
	if opts.help {
		_, err := io.WriteString(stdout, usageText)
		return err
	}
	records, stats, err := mergeFiles(opts.paths, opts.key, opts.timeField)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(stdout)
	for _, record := range records {
		if err := enc.Encode(record); err != nil {
			return err
		}
	}
	if opts.stats {
		fmt.Fprintf(stderr, "shards=%d records=%d merged=%d duplicates=%d missing_time=%d\n",
			stats.Shards, stats.Records, len(records), stats.Duplicates, stats.MissingTime)
	}
	return nil
}

func parseArgs(args []string) (options, error) {
	opts := options{key: "id", timeField: "updated_at"}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--help" || arg == "-h":
			opts.help = true
		case arg == "--stats" || arg == "-s":
			opts.stats = true
		case arg == "--key" || arg == "-k":
			i++
			if i >= len(args) {
				return opts, errors.New("missing value for --key")
			}
			opts.key = args[i]
		case strings.HasPrefix(arg, "--key="):
			opts.key = strings.TrimPrefix(arg, "--key=")
		case arg == "--time-field" || arg == "-t":
			i++
			if i >= len(args) {
				return opts, errors.New("missing value for --time-field")
			}
			opts.timeField = args[i]
		case strings.HasPrefix(arg, "--time-field="):
			opts.timeField = strings.TrimPrefix(arg, "--time-field=")
		case strings.HasPrefix(arg, "-"):
			return opts, fmt.Errorf("unknown flag %q", arg)
		default:
			opts.paths = append(opts.paths, arg)
		}
	}
	if opts.key == "" {
		return opts, errors.New("key field cannot be empty")
	}
	if opts.timeField == "" {
		return opts, errors.New("time field cannot be empty")
	}
	if !opts.help && len(opts.paths) == 0 {
		return opts, errors.New("at least one JSONL file is required")
	}
	return opts, nil
}

const usageText = `Usage: jmerge [flags] file.jsonl [file.jsonl ...]

Merge JSONL shards by key, keeping the record with the newest timestamp.

Flags:
  -k, --key FIELD          Merge key field (default "id")
  -t, --time-field FIELD   Timestamp field (default "updated_at")
  -s, --stats              Print merge statistics to stderr
  -h, --help               Show this help

Timestamps may be RFC3339 strings or Unix seconds. Blank lines are ignored.
`
