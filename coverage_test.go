package timeformat_test

import (
	"strings"
	"testing"
	"time"

	"github.com/chen3feng/timeformat"
)

func TestCFormatEdgeCasesPrint(t *testing.T) {
	midnight := time.Date(2016, 1, 2, 0, 4, 5, 0, time.UTC)
	noon := time.Date(2016, 1, 2, 12, 4, 5, 0, time.UTC)
	long := strings.Repeat("a", 60)

	tests := []struct {
		format string
		tm     time.Time
		want   string
	}{
		{"literal", testTime, "literal"},
		{long, testTime, long},
		{"%e", time.Date(2016, 1, 13, 0, 0, 0, 0, time.UTC), "13"},
		{"%j", time.Date(2016, 12, 31, 0, 0, 0, 0, time.UTC), "366"},
		{"%I", midnight, "12"},
		{"%p", midnight, "AM"},
		{"%P", midnight, "am"},
		{"%p", noon, "PM"},
		{"%P", noon, "pm"},
		{"%Y", time.Date(-1, 1, 2, 0, 0, 0, 0, time.UTC), "-0001"},
	}
	for _, tt := range tests {
		t.Run(tt.format, func(t *testing.T) {
			expectEq(t, timeformat.C(tt.format).Print(tt.tm), tt.want)
		})
	}
}

func TestCFormatEdgeCaseErrors(t *testing.T) {
	tests := []struct {
		format string
		value  string
	}{
		{"%a", "Xyz"},
		{"%A", "Xyz"},
		{"%Y-%m-%d", "2016-04-31"},
		{"%y-%m-%d", "ab-01-02"},
		{"%j", "abc"},
		{"%e", " "},
		{"%e", ""},
		{"%p", "A"},
		{"%z", "+ab:00"},
	}
	for _, tt := range tests {
		t.Run(tt.format+"|"+tt.value, func(t *testing.T) {
			if _, err := timeformat.C(tt.format).Parse(tt.value); err == nil {
				t.Fatalf("Parse(%q, %q) expected an error", tt.format, tt.value)
			}
		})
	}
}
