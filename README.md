# usconv

`usconv` is a small command-line utility written in Go for converting microseconds into readable time values.

The name stands for **microseconds converter**.

It can automatically format a duration or explicitly convert microseconds to milliseconds, seconds, minutes, or hours.

## Features

* Converts microseconds to milliseconds, seconds, minutes, and hours
* Uses Go's readable `time.Duration` format
* Supports multiple values in a single command
* Reads values from standard input
* Works with Unix pipelines
* Supports configurable output precision
* Has no external dependencies
* Builds as a single binary

## Requirements

Go 1.22 or newer is recommended.

Check your installed Go version:

```bash
go version
```

## Build

```bash
go build -trimpath -ldflags="-s -w" -o usconv .
```

Test the binary:

```bash
./usconv 207276
```

Expected output:

```text
207.276ms
```

## Installation

Install the binary into `/usr/local/bin`:

```bash
sudo install -m 0755 usconv /usr/local/bin/usconv
```

The utility can then be called from any directory:

```bash
usconv 207276
```

## Usage

```text
usconv [options] <microseconds> [...]
```

Values can also be passed through standard input:

```text
echo <microseconds> | usconv [options]
```

## Options

```text
-u, --unit <unit>  Output unit: auto, us, ms, s, min, h, all
-p, --precision N  Number of decimal places
-h, --help         Show help
```

The default output unit is `auto`.

The default precision is `3`.

## Output units

| Unit   | Description                        |
| ------ | ---------------------------------- |
| `auto` | Go `time.Duration` readable format |
| `us`   | Microseconds                       |
| `ms`   | Milliseconds                       |
| `s`    | Seconds                            |
| `min`  | Minutes                            |
| `h`    | Hours                              |
| `all`  | All supported representations      |

## Examples

### Automatic formatting

```bash
usconv 207276
```

Output:

```text
207.276ms
```

For a larger value:

```bash
usconv 1854259
```

Output:

```text
1.854259s
```

### Convert to milliseconds

```bash
usconv -u ms 207276
```

Output:

```text
207.276 ms
```

The long option is also supported:

```bash
usconv --unit ms 207276
```

### Convert to seconds

```bash
usconv -u s 1854259
```

Output:

```text
1.854 s
```

Use additional precision when needed:

```bash
usconv -u s -p 6 1854259
```

Output:

```text
1.854259 s
```

### Convert to minutes

```bash
usconv -u min 120000000
```

Output:

```text
2.000 min
```

### Convert to hours

```bash
usconv -u h 7200000000
```

Output:

```text
2.000 h
```

### Show all representations

```bash
usconv -u all 207276
```

Output:

```text
207276 µs = 207.276ms | 207.276 ms | 0.207 s | 0.003 min | 0.000 h
```

For more precise output:

```bash
usconv -u all -p 6 207276
```

Output:

```text
207276 µs = 207.276ms | 207.276000 ms | 0.207276 s | 0.003455 min | 0.000058 h
```

### Convert multiple values

```bash
usconv -u ms 91 134471 207276 1854259
```

Output:

```text
0.091 ms
134.471 ms
207.276 ms
1854.259 ms
```

### Read from standard input

```bash
echo 207276 | usconv -u ms
```

Output:

```text
207.276 ms
```

Multiple values can be provided through a pipeline:

```bash
printf '%s\n' 134471 207276 1854259 | usconv -u auto
```

Output:

```text
134.471ms
207.276ms
1.854259s
```

## Common examples

```bash
usconv -u ms 207276
usconv -u s 207276
usconv -u auto 207276
usconv -u all 207276
```

## Using usconv with logs

Given a log field such as:

```json
"response_time_us": 207276
```

Convert the value to milliseconds:

```bash
usconv -u ms 207276
```

Output:

```text
207.276 ms
```

Extract all `response_time_us` values from a log file and convert them:

```bash
rg -o '"response_time_us":[[:space:]]*[0-9]+' zbld.log |
awk -F: '{gsub(/[[:space:]]/, "", $2); print $2}' |
usconv -u auto
```

Convert the extracted values only to milliseconds:

```bash
rg -o '"response_time_us":[[:space:]]*[0-9]+' zbld.log |
awk -F: '{gsub(/[[:space:]]/, "", $2); print $2}' |
usconv -u ms
```

Tail the log file and convert new values as they appear:

```bash
tail -F zbld.log |
awk 'match($0, /"response_time_us":[[:space:]]*([0-9]+)/, m) && m[1] > 3 { print m[1]; fflush() }' | usconv -u ms
```

Tail the log with slower requests only:

```bash
tail -F zbld.log |
awk 'match($0, /"response_time_us":[[:space:]]*([0-9]+)/, m) && m[1] > 300000 { print m[1]; fflush() }' |
usconv -u ms
```

Find requests slower than 300 milliseconds:

```bash
rg '"response_time_us":' zbld.log |
awk 'match($0, /"response_time_us":[[:space:]]*([0-9]+)/, m) && m[1] > 300000'
```

`300 ms` is equal to:

```text
300000 µs
```

## Conversion reference

```text
1 millisecond = 1,000 microseconds
1 second      = 1,000,000 microseconds
1 minute      = 60,000,000 microseconds
1 hour        = 3,600,000,000 microseconds
```

Formulas:

```text
milliseconds = microseconds / 1,000
seconds      = microseconds / 1,000,000
minutes      = microseconds / 60,000,000
hours        = microseconds / 3,600,000,000
```

## Error handling

An invalid value produces an error:

```bash
usconv test
```

Output:

```text
usconv: "test" is not a valid integer
```

An unsupported unit also produces an error:

```bash
usconv -u days 207276
```

Output:

```text
usconv: unsupported unit "days"; use auto, us, ms, s, min, h, or all
```

Display the help message:

```bash
usconv --help
```

## Build with Make

The project includes a `Makefile` for building `usconv` for the current operating system and for Linux.

### Build for the current system

```bash
make
```

This is equivalent to:

```bash
make build-current
```

The resulting binary will be placed in the `bin` directory.

Examples:

```text
bin/usconv-darwin-arm64
bin/usconv-darwin-amd64
bin/usconv-linux-amd64
```

The exact file name depends on the current operating system and CPU architecture.

### Build for Linux

```bash
make build-linux
```

This creates:

```text
bin/usconv-linux-amd64
```

### Build for the current system and Linux

```bash
make build-all
```

### Build for a custom platform

You can override `GOOS` and `GOARCH`:

```bash
make build-current GOOS=linux GOARCH=arm64
```

For example, to build for Linux ARM64:

```text
bin/usconv-linux-arm64
```

### Build a release version

```bash
make build-all VERSION=0.1.0
```

### Install locally

```bash
sudo make install
```

This installs the binary as:

```text
/usr/local/bin/usconv
```

After installation:

```bash
usconv 207276
```

### Run tests

```bash
make test
```

### Format the source code

```bash
make fmt
```

### Update Go modules

```bash
make tidy
```

### Remove generated binaries

```bash
make clean
```


## Uninstall

```bash
sudo rm -f /usr/local/bin/usconv
```

## License

MIT
