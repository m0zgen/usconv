package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	if len(os.Args) > 1 {
		for _, arg := range os.Args[1:] {
			if err := printDuration(arg); err != nil {
				fmt.Fprintf(os.Stderr, "error: %v\n", err)
				os.Exit(1)
			}
		}
		return
	}

	// Поддержка stdin:
	// echo 207276 | usconv
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(bufio.ScanWords)

	found := false

	for scanner.Scan() {
		found = true

		if err := printDuration(scanner.Text()); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "error reading stdin: %v\n", err)
		os.Exit(1)
	}

	if !found {
		fmt.Fprintf(os.Stderr, "usage: %s <microseconds> [...]\n", os.Args[0])
		os.Exit(1)
	}
}

func printDuration(value string) error {
	value = strings.TrimSpace(value)

	microseconds, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return fmt.Errorf("%q is not a valid integer", value)
	}

	duration := time.Duration(microseconds) * time.Microsecond

	fmt.Printf(
		"%d µs = %s | %.3f ms | %.6f s | %.6f min | %.6f h\n",
		microseconds,
		duration,
		float64(microseconds)/1_000,
		float64(microseconds)/1_000_000,
		float64(microseconds)/60_000_000,
		float64(microseconds)/3_600_000_000,
	)

	return nil
}