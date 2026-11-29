package timeformat_test

import (
	"testing"
	"time"

	"github.com/chen3feng/timeformat"
)

func TestZonePrint(t *testing.T) {
	cases := []struct {
		loc    *time.Location
		offset string
		name   string
	}{
		{time.UTC, "+0000", "UTC"},
		{time.FixedZone("CST", 8*3600), "+0800", "CST"},
		{time.FixedZone("EST", -5*3600), "-0500", "EST"},
		{time.FixedZone("NPT", 5*3600+45*60), "+0545", "NPT"},
	}
	for _, c := range cases {
		tm := time.Date(2016, 1, 2, 15, 4, 5, 0, c.loc)
		expectEq(t, timeformat.C("%z").Print(tm), c.offset)
		expectEq(t, timeformat.C("%Z").Print(tm), c.name)
	}
}

func TestZoneOffsetParse(t *testing.T) {
	tests := []struct {
		format string
		value  string
		want   time.Time
		offset int
	}{
		{"%Y-%m-%dT%H:%M:%S%z", "2016-01-02T15:04:05+0800", time.Date(2016, 1, 2, 7, 4, 5, 0, time.UTC), 8 * 3600},
		{"%Y-%m-%dT%H:%M:%S%z", "2016-01-02T15:04:05+08:00", time.Date(2016, 1, 2, 7, 4, 5, 0, time.UTC), 8 * 3600},
		{"%Y-%m-%dT%H:%M:%S%z", "2016-01-02T15:04:05-0500", time.Date(2016, 1, 2, 20, 4, 5, 0, time.UTC), -5 * 3600},
		{"%Y-%m-%dT%H:%M:%S%z", "2016-01-02T15:04:05-07:30", time.Date(2016, 1, 2, 22, 34, 5, 0, time.UTC), -(7*3600 + 30*60)},
	}
	for _, tt := range tests {
		t.Run(tt.value, func(t *testing.T) {
			got, err := timeformat.C(tt.format).Parse(tt.value)
			expectNoError(t, err)
			expectTrue(t, tt.want.Equal(got))
			_, offset := got.Zone()
			expectEq(t, offset, tt.offset)
		})
	}
}

func TestZoneNameParse(t *testing.T) {
	got, err := timeformat.C("%Y-%m-%d %H:%M:%S %Z").Parse("2016-01-02 15:04:05 UTC")
	expectNoError(t, err)
	expectTrue(t, localDate(2016, 1, 2, 15, 4, 5).Equal(got))
}

func TestZoneRoundTrip(t *testing.T) {
	zone := time.FixedZone("X", -(7*3600 + 30*60))
	tm := time.Date(2016, 1, 2, 15, 4, 5, 0, zone)
	f := timeformat.C("%Y-%m-%dT%H:%M:%S%z")
	s := f.Print(tm)
	expectEq(t, s, "2016-01-02T15:04:05-0730")

	got, err := f.Parse(s)
	expectNoError(t, err)
	expectTrue(t, tm.Equal(got))
	_, offset := got.Zone()
	expectEq(t, offset, -(7*3600 + 30*60))
}

func TestCInLocation(t *testing.T) {
	loc := time.FixedZone("X", 3*3600)
	got, err := timeformat.CInLocation(loc, "%Y-%m-%d %H:%M:%S").Parse("2016-01-02 15:04:05")
	expectNoError(t, err)
	expectTrue(t, time.Date(2016, 1, 2, 15, 4, 5, 0, loc).Equal(got))

	// A zone offset in the value wins over the configured location.
	got, err = timeformat.CInLocation(loc, "%Y-%m-%dT%H:%M:%S%z").Parse("2016-01-02T15:04:05+0800")
	expectNoError(t, err)
	_, offset := got.Zone()
	expectEq(t, offset, 8*3600)
}

func TestGoInLocation(t *testing.T) {
	loc := time.FixedZone("X", 3*3600)
	got, err := timeformat.GoInLocation(loc, "2006-01-02 15:04:05").Parse("2016-01-02 15:04:05")
	expectNoError(t, err)
	expectTrue(t, time.Date(2016, 1, 2, 15, 4, 5, 0, loc).Equal(got))
}

func TestDefaultParseLocationAgrees(t *testing.T) {
	cTime, err := timeformat.C("%Y-%m-%d %H:%M:%S").Parse("2016-01-02 15:04:05")
	expectNoError(t, err)
	goTime, err := timeformat.Go("2006-01-02 15:04:05").Parse("2016-01-02 15:04:05")
	expectNoError(t, err)
	expectTrue(t, cTime.Equal(goTime))
}

func TestZoneErrors(t *testing.T) {
	tests := []struct {
		format string
		value  string
	}{
		{"%z", "+08"},
		{"%z", "0800"},
		{"%z", "+ab00"},
		{"%z", "+2400"},
		{"%z", "+0860"},
		{"%Z", "123"},
	}
	for _, tt := range tests {
		t.Run(tt.format+"|"+tt.value, func(t *testing.T) {
			if _, err := timeformat.C(tt.format).Parse(tt.value); err == nil {
				t.Fatalf("Parse(%q, %q) expected an error", tt.format, tt.value)
			}
		})
	}
}
