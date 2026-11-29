package timeformat

import (
	"testing"
	"time"
)

func TestValidDay(t *testing.T) {
	tests := []struct {
		year  int
		month time.Month
		day   int
		want  bool
	}{
		{2021, time.January, 0, false},
		{2021, time.January, 32, false},
		{2021, time.January, 31, true},
		{2021, time.April, 30, true},
		{2021, time.April, 31, false},
		{2021, time.June, 31, false},
		{2021, time.September, 31, false},
		{2021, time.November, 31, false},
		{2021, time.February, 28, true},
		{2021, time.February, 29, false},
		{2020, time.February, 29, true},
		{1900, time.February, 29, false},
		{2000, time.February, 29, true},
	}
	for _, tt := range tests {
		if got := validDay(tt.year, tt.month, tt.day); got != tt.want {
			t.Errorf("validDay(%d, %v, %d) = %v, want %v",
				tt.year, tt.month, tt.day, got, tt.want)
		}
	}
}
