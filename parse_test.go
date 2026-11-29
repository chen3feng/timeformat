package timeformat_test

import (
	"testing"
	"time"

	"github.com/chen3feng/timeformat"
)

func TestParseValid(t *testing.T) {
	tests := []struct {
		format string
		value  string
		want   time.Time
	}{
		{"%Y-%m-%d %H:%M:%S", "2021-09-03 04:05:06", time.Date(2021, 9, 3, 4, 5, 6, 0, time.Local)},
		{"%Y-%b-%d", "2021-Sep-03", time.Date(2021, 9, 3, 0, 0, 0, 0, time.Local)},
		{"%Y-%B-%d", "2021-September-03", time.Date(2021, 9, 3, 0, 0, 0, 0, time.Local)},
		{"%Y-%m-%d", "2020-02-29", time.Date(2020, 2, 29, 0, 0, 0, 0, time.Local)},
	}
	for _, tt := range tests {
		t.Run(tt.format, func(t *testing.T) {
			got, err := timeformat.C(tt.format).Parse(tt.value)
			expectNoError(t, err)
			expectTrue(t, tt.want.Equal(got))
		})
	}
}

func TestParsePartial(t *testing.T) {
	got, err := timeformat.C("%Y").Parse("2021")
	expectNoError(t, err)
	expectTrue(t, time.Date(2021, 1, 1, 0, 0, 0, 0, time.Local).Equal(got))
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		format string
		value  string
	}{
		{"%Y-%m-%d", ""},
		{"%Y-%m-%d", "2021-09"},
		{"%Y-%m-%d", "2021-09-03extra"},
		{"%Y-%m-%d", "abcd-09-03"},
		{"%Y-%m-%d", "2021-13-03"},
		{"%Y-%m-%d", "2021-00-03"},
		{"%Y-%m-%d", "2021-02-30"},
		{"%Y-%m-%d", "2021-09-32"},
		{"%Y-%m-%d", "2021-aa-03"},
		{"%Y-%b-%d", "2021-Xyz-03"},
		{"%Y-%B-%d", "2021-Xyz-03"},
		{"%Y-%m-%d %H:%M:%S", "2021-09-03 24:00:00"},
		{"%Y-%m-%d %H:%M:%S", "2021-09-03 00:60:00"},
		{"%Y-%m-%d %H:%M:%S", "2021-09-03 00:00:60"},
	}
	for _, tt := range tests {
		t.Run(tt.format+"|"+tt.value, func(t *testing.T) {
			if _, err := timeformat.C(tt.format).Parse(tt.value); err == nil {
				t.Fatalf("Parse(%q, %q) expected an error", tt.format, tt.value)
			}
		})
	}
}

func TestParseDoesNotPanicOnShortInput(t *testing.T) {
	for _, value := range []string{"", "2", "20", "202", "2021", "2021-", "2021-0", "2021-09-"} {
		if _, err := timeformat.C("%Y-%m-%d").Parse(value); err == nil {
			t.Errorf("Parse(%q) expected an error", value)
		}
	}
}
