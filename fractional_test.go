package timeformat_test

import (
	"testing"
	"time"

	"github.com/chen3feng/timeformat"
)

func TestFractionalSecondsPrint(t *testing.T) {
	tests := []struct {
		nsec   int
		format string
		want   string
	}{
		{123456789, "%f", "123456"},
		{123456789, "%N", "123456789"},
		{0, "%f", "000000"},
		{0, "%N", "000000000"},
		{5, "%N", "000000005"},
	}
	for _, tt := range tests {
		t.Run(tt.format, func(t *testing.T) {
			tm := time.Date(2016, 1, 2, 15, 4, 5, tt.nsec, time.UTC)
			expectEq(t, timeformat.C(tt.format).Print(tm), tt.want)
		})
	}
}

func TestFractionalSecondsParse(t *testing.T) {
	tests := []struct {
		format string
		value  string
		nsec   int
	}{
		{"%Y-%m-%d %H:%M:%S.%N", "2016-01-02 15:04:05.123456789", 123456789},
		{"%Y-%m-%d %H:%M:%S.%N", "2016-01-02 15:04:05.5", 500000000},
		{"%Y-%m-%d %H:%M:%S.%N", "2016-01-02 15:04:05.12", 120000000},
		{"%Y-%m-%d %H:%M:%S.%N", "2016-01-02 15:04:05.000000000", 0},
		{"%Y-%m-%d %H:%M:%S.%f", "2016-01-02 15:04:05.123456", 123456000},
		{"%Y-%m-%d %H:%M:%S.%f", "2016-01-02 15:04:05.123", 123000000},
		{"%Y-%m-%d %H:%M:%S.%f", "2016-01-02 15:04:05.1", 100000000},
	}
	for _, tt := range tests {
		t.Run(tt.format+"|"+tt.value, func(t *testing.T) {
			got, err := timeformat.C(tt.format).Parse(tt.value)
			expectNoError(t, err)
			want := time.Date(2016, 1, 2, 15, 4, 5, tt.nsec, time.Local)
			expectTrue(t, want.Equal(got))
		})
	}
}

func TestFractionalSecondsRoundTrip(t *testing.T) {
	for _, nsec := range []int{0, 1, 123456000, 123456789} {
		tm := time.Date(2016, 1, 2, 15, 4, 5, nsec, time.Local)
		format := "%Y-%m-%d %H:%M:%S.%N"
		got, err := timeformat.C(format).Parse(timeformat.C(format).Print(tm))
		expectNoError(t, err)
		expectTrue(t, tm.Equal(got))
	}
}

func TestFractionalSecondsErrors(t *testing.T) {
	tests := []struct {
		format string
		value  string
	}{
		{"%S.%N", "05."},
		{"%S.%N", "05.abc"},
		{"%S.%f", "05.1234567"},
		{"%S.%N", "05.1234567890"},
	}
	for _, tt := range tests {
		t.Run(tt.format+"|"+tt.value, func(t *testing.T) {
			if _, err := timeformat.C(tt.format).Parse(tt.value); err == nil {
				t.Fatalf("Parse(%q, %q) expected an error", tt.format, tt.value)
			}
		})
	}
}
