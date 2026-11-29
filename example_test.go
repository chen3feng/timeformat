package timeformat_test

import (
	"fmt"
	"time"

	"github.com/chen3feng/timeformat"
)

func ExampleC() {
	f := timeformat.C("%Y-%m-%d %H:%M:%S")
	t := time.Date(2016, 1, 2, 15, 4, 5, 0, time.UTC)
	fmt.Println(f.Print(t))
	// Output: 2016-01-02 15:04:05
}

func ExampleFormat() {
	var f timeformat.Format = timeformat.C("%Y-%m-%d")
	t, err := f.Parse("2016-01-02")
	fmt.Println(t.Format("2006-01-02"), err)
	// Output: 2016-01-02 <nil>
}

func ExampleCInLocation() {
	f := timeformat.CInLocation(time.UTC, "%Y-%m-%d %H:%M:%S")
	t, err := f.Parse("2016-01-02 15:04:05")
	fmt.Println(t.Format(time.RFC3339), err)
	// Output: 2016-01-02T15:04:05Z <nil>
}

func ExampleGo() {
	f := timeformat.Go("2006-01-02")
	t := time.Date(2016, 1, 2, 0, 0, 0, 0, time.UTC)
	fmt.Println(f.Print(t))
	// Output: 2016-01-02
}
