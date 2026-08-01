package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"strconv"
	"time"
)

const usageText = `Usage:
  usconv [options] <microseconds> [...]
  echo <microseconds> | usconv [options]

Options:
  -u, --unit <unit>  Output unit: auto, us, ms, s, min, h, all
  -p, --precision N  Number of decimal places (default: 3)
  -h, --help         Show this help

Examples:
  usconv 207276
  usconv -u ms 207276
  usconv --unit s --precision 6 207276
  usconv -u all 207276
  echo 1854259 | usconv -u auto

Streaming:
  tail -F app.log |
    awk 'match($0, /"response_time_us":[[:space:]]*([0-9]+)/, m) {
      print m[1]
      fflush()
    }' |
    usconv -u ms
`

type options struct {
	unit      string
	precision int
}

func main() {
	var opts options
	var showHelp bool

	flag.StringVar(&opts.unit, "u", "auto", "output unit")
	flag.StringVar(&opts.unit, "unit", "auto", "output unit")

	flag.IntVar(&opts.precision, "p", 3, "number of decimal places")
	flag.IntVar(&opts.precision, "precision", 3, "number of decimal places")

	flag.BoolVar(&showHelp, "h", false, "show help")
	flag.BoolVar(&showHelp, "help", false, "show help")

	flag.Usage = func() {
		fmt.Fprint(flag.CommandLine.Output(), usageText)
	}

	flag.Parse()

	if showHelp {
		flag.Usage()
		return
	}

	if err := validateOptions(opts); err != nil {
		exitError(err)
	}

	args := flag.Args()

	// Process command-line arguments.
	if len(args) > 0 {
		for _, value := range args {
			if err := processValue(value, opts); err != nil {
				exitError(err)
			}
		}

		return
	}

	// No arguments: check whether stdin is a terminal or a pipe.
	info, err := os.Stdin.Stat()
	if err != nil {
		exitError(fmt.Errorf("inspect stdin: %w", err))
	}

	if info.Mode()&os.ModeCharDevice != 0 {
		flag.Usage()
		os.Exit(1)
	}

	// Process stdin as a stream.
	// Each value is converted immediately without waiting for EOF.
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(bufio.ScanWords)

	for scanner.Scan() {
		if err := processValue(scanner.Text(), opts); err != nil {
			// In streaming mode, skip invalid values instead of stopping
			// the entire pipeline.
			fmt.Fprintf(os.Stderr, "usconv: %v\n", err)
		}
	}

	if err := scanner.Err(); err != nil {
		exitError(fmt.Errorf("read stdin: %w", err))
	}
}

func validateOptions(opts options) error {
	switch opts.unit {
	case "auto", "us", "ms", "s", "min", "h", "all":
	default:
		return fmt.Errorf(
			"unsupported unit %q; use auto, us, ms, s, min, h, or all",
			opts.unit,
		)
	}

	if opts.precision < 0 || opts.precision > 12 {
		return errors.New("precision must be between 0 and 12")
	}

	return nil
}

func processValue(value string, opts options) error {
	microseconds, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return fmt.Errorf("%q is not a valid integer", value)
	}

	result, err := formatDuration(microseconds, opts)
	if err != nil {
		return err
	}

	fmt.Println(result)

	return nil
}

func formatDuration(microseconds int64, opts options) (string, error) {
	switch opts.unit {
	case "auto":
		duration, err := durationFromMicroseconds(microseconds)
		if err != nil {
			return "", err
		}

		return duration.String(), nil

	case "us":
		return fmt.Sprintf("%d µs", microseconds), nil

	case "ms":
		return formatFloat(
			float64(microseconds)/1_000,
			opts.precision,
			"ms",
		), nil

	case "s":
		return formatFloat(
			float64(microseconds)/1_000_000,
			opts.precision,
			"s",
		), nil

	case "min":
		return formatFloat(
			float64(microseconds)/60_000_000,
			opts.precision,
			"min",
		), nil

	case "h":
		return formatFloat(
			float64(microseconds)/3_600_000_000,
			opts.precision,
			"h",
		), nil

	case "all":
		duration, err := durationFromMicroseconds(microseconds)
		if err != nil {
			return "", err
		}

		return fmt.Sprintf(
			"%d µs = %s | %.*f ms | %.*f s | %.*f min | %.*f h",
			microseconds,
			duration,
			opts.precision,
			float64(microseconds)/1_000,
			opts.precision,
			float64(microseconds)/1_000_000,
			opts.precision,
			float64(microseconds)/60_000_000,
			opts.precision,
			float64(microseconds)/3_600_000_000,
		), nil
	}

	return "", fmt.Errorf("unsupported unit %q", opts.unit)
}

func durationFromMicroseconds(microseconds int64) (time.Duration, error) {
	const (
		maxMicroseconds = int64(^uint64(0)>>1) / int64(time.Microsecond)
		minMicroseconds = -maxMicroseconds - 1
	)

	if microseconds > maxMicroseconds || microseconds < minMicroseconds {
		return 0, fmt.Errorf(
			"value %d µs is too large for time.Duration",
			microseconds,
		)
	}

	return time.Duration(microseconds) * time.Microsecond, nil
}

func formatFloat(value float64, precision int, unit string) string {
	return fmt.Sprintf("%.*f %s", precision, value, unit)
}

func exitError(err error) {
	fmt.Fprintf(os.Stderr, "usconv: %v\n", err)
	os.Exit(1)
}
