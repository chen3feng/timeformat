package timeformat_test

import (
	"testing"
	"time"

	"github.com/chen3feng/timeformat"
)

func localDate(year int, month time.Month, day, hour, minute, second int) time.Time {
	return time.Date(year, month, day, hour, minute, second, 0, time.Local)
}

func TestCFormatSpecifiersPrint(t *testing.T) {
	tests := []struct {
		format string
		want   string
	}{
		{"%Y", "2016"},
		{"%y", "16"},
		{"%m", "01"},
		{"%b", "Jan"},
		{"%h", "Jan"},
		{"%B", "January"},
		{"%d", "02"},
		{"%e", " 2"},
		{"%H", "15"},
		{"%I", "03"},
		{"%p", "PM"},
		{"%P", "pm"},
		{"%M", "04"},
		{"%S", "05"},
		{"%a", "Sat"},
		{"%A", "Saturday"},
		{"%j", "002"},
		{"%F", "2016-01-02"},
		{"%T", "15:04:05"},
		{"%R", "15:04"},
		{"%D", "01/02/16"},
		{"%r", "03:04:05 PM"},
		{"%n", "\n"},
		{"%t", "\t"},
		{"100%%", "100%"},
		{"%Q", "%Q"},
		{"abc%", "abc%"},
	}
	for _, tt := range tests {
		t.Run(tt.format, func(t *testing.T) {
			expectEq(t, timeformat.C(tt.format).Print(testTime), tt.want)
		})
	}
}

func TestCFormatSpecifiersParse(t *testing.T) {
	tests := []struct {
		format string
		value  string
		want   time.Time
	}{
		{"%Y-%m-%d %H:%M:%S", "2016-01-02 15:04:05", localDate(2016, 1, 2, 15, 4, 5)},
		{"%F %T", "2016-01-02 15:04:05", localDate(2016, 1, 2, 15, 4, 5)},
		{"%Y-%m-%d %I:%M:%S %p", "2016-01-02 03:04:05 PM", localDate(2016, 1, 2, 15, 4, 5)},
		{"%Y-%m-%d %I:%M:%S %P", "2016-01-02 03:04:05 pm", localDate(2016, 1, 2, 15, 4, 5)},
		{"%Y-%m-%d %I:%M:%S %p", "2016-01-02 12:00:00 AM", localDate(2016, 1, 2, 0, 0, 0)},
		{"%Y-%m-%d %I:%M:%S %p", "2016-01-02 12:00:00 PM", localDate(2016, 1, 2, 12, 0, 0)},
		{"%Y-%m-%d %a", "2016-01-02 Sat", localDate(2016, 1, 2, 0, 0, 0)},
		{"%Y-%m-%d %A", "2016-01-02 Saturday", localDate(2016, 1, 2, 0, 0, 0)},
		{"%Y-%j", "2016-002", localDate(2016, 1, 2, 0, 0, 0)},
		{"%Y-%j", "2016-366", localDate(2016, 12, 31, 0, 0, 0)},
		{"%y-%m-%d", "16-01-02", localDate(2016, 1, 2, 0, 0, 0)},
		{"%y-%m-%d", "69-01-02", localDate(1969, 1, 2, 0, 0, 0)},
		{"%y-%m-%d", "68-01-02", localDate(2068, 1, 2, 0, 0, 0)},
		{"%Y-%m-%e", "2016-01- 2", localDate(2016, 1, 2, 0, 0, 0)},
		{"%Y-%m-%e", "2016-01-02", localDate(2016, 1, 2, 0, 0, 0)},
		{"%D", "01/02/16", localDate(2016, 1, 2, 0, 0, 0)},
		{"%Y-%m-%d %r", "2016-01-02 03:04:05 PM", localDate(2016, 1, 2, 15, 4, 5)},
	}
	for _, tt := range tests {
		t.Run(tt.format+"|"+tt.value, func(t *testing.T) {
			got, err := timeformat.C(tt.format).Parse(tt.value)
			expectNoError(t, err)
			expectTrue(t, tt.want.Equal(got))
		})
	}
}

func TestCFormatLiteralPercentAndUnknown(t *testing.T) {
	got, err := timeformat.C("%Y%%%m").Parse("2016%01")
	expectNoError(t, err)
	expectTrue(t, localDate(2016, 1, 1, 0, 0, 0).Equal(got))

	got, err = timeformat.C("%Q").Parse("%Q")
	expectNoError(t, err)
	expectTrue(t, localDate(0, 1, 1, 0, 0, 0).Equal(got))
}

func TestCFormatSpecifierErrors(t *testing.T) {
	tests := []struct {
		format string
		value  string
	}{
		{"%I", "00"},
		{"%I", "13"},
		{"%p", "XM"},
		{"%j", "000"},
		{"%j", "367"},
		{"%Y-%j", "2015-366"},
		{"%e", "32"},
	}
	for _, tt := range tests {
		t.Run(tt.format+"|"+tt.value, func(t *testing.T) {
			if _, err := timeformat.C(tt.format).Parse(tt.value); err == nil {
				t.Fatalf("Parse(%q, %q) expected an error", tt.format, tt.value)
			}
		})
	}
}
