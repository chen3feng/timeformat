package timeformat_test

import (
	"testing"

	"github.com/chen3feng/timeformat"
)

func FuzzParse(f *testing.F) {
	seeds := [][2]string{
		{"%Y-%m-%d %H:%M:%S", "2021-09-03 00:00:00"},
		{"%Y-%b-%d", "2021-Sep-03"},
		{"%Y-%B-%d", "2021-September-03"},
		{"%Y-%m-%d", "2021-09"},
		{"%Y", "2021"},
	}
	for _, s := range seeds {
		f.Add(s[0], s[1])
	}
	f.Fuzz(func(t *testing.T, format, value string) {
		// Parse must return an error or a value, but never panic.
		_, _ = timeformat.C(format).Parse(value)
	})
}
