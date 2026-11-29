# timeformat

[![Go](https://github.com/chen3feng/timeformat/actions/workflows/go.yml/badge.svg)](https://github.com/chen3feng/timeformat/actions/workflows/go.yml)
[![Gosec](https://github.com/chen3feng/timeformat/actions/workflows/gosec.yml/badge.svg)](https://github.com/chen3feng/timeformat/actions/workflows/gosec.yml)
[![Coverage Status](https://coveralls.io/repos/github/chen3feng/timeformat/badge.svg?branch=master)](https://coveralls.io/github/chen3feng/timeformat?branch=master)
[![Go Report Card](https://goreportcard.com/badge/github.com/chen3feng/timeformat)](https://goreportcard.com/report/github.com/chen3feng/timeformat)
[![Go Reference](https://pkg.go.dev/badge/github.com/chen3feng/timeformat.svg)](https://pkg.go.dev/github.com/chen3feng/timeformat)
[![License](https://img.shields.io/github/license/chen3feng/timeformat)](LICENSE)

`timeformat` is a small Go library for formatting and parsing dates and times
with C `strftime`-style layouts, plus thin wrappers around Go reference-time
layouts.

## Install

```sh
go get github.com/chen3feng/timeformat
```

The module requires Go 1.19 or newer.

## Usage

```go
package main

import (
    "fmt"
    "time"

    "github.com/chen3feng/timeformat"
)

func main() {
    f := timeformat.C("%Y-%m-%d %H:%M:%S")
    fmt.Println(f.Print(time.Date(2016, 1, 2, 15, 4, 5, 0, time.UTC)))
    // 2016-01-02 15:04:05

    t, err := f.Parse("2016-01-02 15:04:05")
    if err != nil {
        panic(err)
    }
    fmt.Println(t.Year(), t.Month(), t.Day())
    // 2016 January 2
}
```

## Formats

All formats implement the `Format` interface:

```go
type Format interface {
    Print(time.Time) string
    Parse(value string) (time.Time, error)
}
```

Constructors:

| Constructor | Description |
|-------------|-------------|
| `C(format)` | C `strftime`-style layout. Parses unzoned values in `time.Local`. |
| `CInLocation(loc, format)` | Like `C`, but parses unzoned values in `loc`. |
| `Go(layout)` | Go reference-time layout. Parses unzoned values in `time.Local`. |
| `GoInLocation(loc, layout)` | Like `Go`, but parses unzoned values in `loc`. |

## Supported C specifiers

| Specifier | Description | Example |
|-----------|-------------|---------|
| `%Y` | Four-digit year | `2016` |
| `%y` | Two-digit year (00-68 -> 2000-2068, 69-99 -> 1969-1999) | `16` |
| `%m` | Zero-padded month | `01` |
| `%b`, `%h` | Abbreviated month name | `Jan` |
| `%B` | Full month name | `January` |
| `%d` | Zero-padded day of month | `02` |
| `%e` | Space-padded day of month | `" 2"` |
| `%H` | 24-hour clock | `15` |
| `%I` | 12-hour clock | `03` |
| `%p`, `%P` | AM/PM marker, upper/lower case | `PM` / `pm` |
| `%M` | Zero-padded minute | `04` |
| `%S` | Zero-padded second | `05` |
| `%f` | Microseconds (extension) | `123456` |
| `%N` | Nanoseconds (extension) | `123456789` |
| `%a` | Abbreviated weekday name | `Sat` |
| `%A` | Full weekday name | `Saturday` |
| `%j` | Zero-padded day of year | `002` |
| `%z` | Numeric UTC offset | `+0800` |
| `%Z` | Zone abbreviation | `CST` |
| `%%` | Literal percent sign | `%` |
| `%F` | Equivalent to `%Y-%m-%d` | `2016-01-02` |
| `%T` | Equivalent to `%H:%M:%S` | `15:04:05` |
| `%R` | Equivalent to `%H:%M` | `15:04` |
| `%D` | Equivalent to `%m/%d/%y` | `01/02/16` |
| `%r` | Equivalent to `%I:%M:%S %p` | `03:04:05 PM` |
| `%n`, `%t` | Newline and tab | |

Unknown specifiers are preserved literally, so `C("%Q")` prints and parses
`%Q`. `%h` is an alias of `%b`, as in C; use `%I` for the 12-hour clock.

## Parsing behavior

- `Parse` returns an error for malformed input and never panics.
- Input shorter than the format, invalid digits, out-of-range fields, impossible
  calendar dates, and trailing characters are all rejected.
- When a format omits the month or day, they default to January and 1.
- Values without a zone offset are parsed in `time.Local` unless a location is
  given with `CInLocation` or `GoInLocation`.
- `%z` accepts `+HHMM`, `-HHMM`, `+HH:MM`, and `-HH:MM`, and its offset takes
  precedence over the configured location.
- `%Z` parsing is best-effort: the abbreviation is consumed but cannot be
  mapped to an offset reliably.

## License

Apache License 2.0. See [LICENSE](LICENSE).
