package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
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

	values, err := collectValues(flag.Args(), os.Stdin)
	if err != nil {
		exitError(err)
	}

	if len(values) == 0 {
		flag.Usage()
		os.Exit(1)
	}

	for _, value := range values {
		microseconds, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			exitError(fmt.Errorf("%q is not a valid integer", value))
		}

		fmt.Println(formatDuration(microseconds, opts))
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

func collectValues(args []string, input io.Reader) ([]string, error) {
	if len(args) > 0 {
		return args, nil
	}

	info, err := os.Stdin.Stat()
	if err != nil {
		return nil, fmt.Errorf("inspect stdin: %w", err)
	}

	if info.Mode()&os.ModeCharDevice != 0 {
		return nil, nil
	}

	scanner := bufio.NewScanner(input)
	scanner.Split(bufio.ScanWords)

	var values []string

	for scanner.Scan() {
		values = append(values, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read stdin: %w", err)
	}

	return values, nil
}

func formatDuration(microseconds int64, opts options) string {
	switch opts.unit {
	case "auto":
		duration := time.Duration(microseconds) * time.Microsecond
		return duration.String()

	case "us":
		return fmt.Sprintf("%d µs", microseconds)

	case "ms":
		return formatFloat(float64(microseconds)/1_000, opts.precision, "ms")

	case "s":
		return formatFloat(float64(microseconds)/1_000_000, opts.precision, "s")

	case "min":
		return formatFloat(float64(microseconds)/60_000_000, opts.precision, "min")

	case "h":
		return formatFloat(float64(microseconds)/3_600_000_000, opts.precision, "h")

	case "all":
		duration := time.Duration(microseconds) * time.Microsecond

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
		)
	}

	return ""
}

func formatFloat(value float64, precision int, unit string) string {
	return fmt.Sprintf("%.*f %s", precision, value, unit)
}

func exitError(err error) {
	fmt.Fprintf(os.Stderr, "usconv: %v\n", err)
	os.Exit(1)
}