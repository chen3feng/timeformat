package timeformat

import (
	"time"
)

// GoFormat represents a Go reference-time layout, such as time.RFC3339.
type GoFormat struct {
	layout string
	// loc is the location used by Parse when the value has no zone offset.
	// A nil loc means time.Local.
	loc *time.Location
}

// Go returns a Go reference-time format. Parse uses time.Local for values that
// do not contain a zone offset.
func Go(layout string) Format {
	return &GoFormat{layout: layout}
}

// GoInLocation is like Go but parses values without a zone offset in loc.
// A nil loc means time.Local.
func GoInLocation(loc *time.Location, layout string) Format {
	return &GoFormat{layout: layout, loc: loc}
}

func (f GoFormat) Print(t time.Time) string {
	return t.Format(f.layout)
}

func (f GoFormat) Parse(value string) (time.Time, error) {
	loc := f.loc
	if loc == nil {
		loc = time.Local
	}
	return time.ParseInLocation(f.layout, value, loc)
}
