// Package timeformat formats and parses dates and times with C strftime-style
// layouts, plus thin wrappers around Go reference-time layouts.
//
// A Format converts between time.Time and strings:
//
//	f := timeformat.C("%Y-%m-%d %H:%M:%S")
//	s := f.Print(time.Now())
//	t, err := f.Parse(s)
//
// Parse returns an error for malformed input and never panics. Values without
// a zone offset are parsed in time.Local by default; use CInLocation or
// GoInLocation to choose another location.
//
// The C format supports the common strftime specifiers plus a few extensions
// such as %f and %N for fractional seconds. See the README for the full table.
package timeformat
