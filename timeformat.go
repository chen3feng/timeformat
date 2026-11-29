package timeformat

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Format interface {
	Print(time.Time) string
	Parse(value string) (time.Time, error)
}

type brokenTime struct {
	year                 int
	month                time.Month
	day                  int
	hour, minute, second int
	nsec                 int
	loc                  *time.Location

	// Intermediate values used to resolve 12-hour clocks and day-of-year.
	hour12    int
	hasHour12 bool
	pm        bool
	hasAMPM   bool
	yday      int
	hasYDay   bool
}

type fieldKind int

const (
	fieldKind_Literal    fieldKind = iota
	fieldKind_Year4                // 2022
	fieldKind_Year2                // 22
	fieldKind_Month                // January
	fieldKind_Month1               // 1
	fieldKind_Month2               // 01
	fieldKind_Month3               // Jan
	fieldKind_Day                  // 1
	fieldKind_Day2                 // 01
	fieldKind_DaySpace             // ' 1'
	fieldKind_Hour24               // 15
	fieldKind_Hour12               // 03
	fieldKind_Minute               // 5
	fieldKind_Minute2              // 05
	fieldKind_Second               // 5
	fieldKind_Second2              // 05
	fieldKind_Micro                // 123456
	fieldKind_Nano                 // 123456789
	fieldKind_Weekday              // Monday
	fieldKind_Weekday3             // Mon
	fieldKind_Weekday1             // 1
	fieldKind_YearDay              // 001
	fieldKind_ZoneOffset           // +0800
	fieldKind_ZoneName             // CST
	fieldKind_AMPM                 // AM PM
	fieldKind_ampm                 // am pm
)

type fieldSpec struct {
	kind fieldKind
	name string
}

type baseFormat struct {
	format string
	fields []fieldSpec
	// loc is the location used by Parse when the value has no zone offset.
	// A nil loc means time.Local.
	loc *time.Location
}

var longDayNames = []string{
	"Sunday",
	"Monday",
	"Tuesday",
	"Wednesday",
	"Thursday",
	"Friday",
	"Saturday",
}

var shortDayNames = []string{
	"Sun",
	"Mon",
	"Tue",
	"Wed",
	"Thu",
	"Fri",
	"Sat",
}

var shortMonthNames = []string{
	"Jan",
	"Feb",
	"Mar",
	"Apr",
	"May",
	"Jun",
	"Jul",
	"Aug",
	"Sep",
	"Oct",
	"Nov",
	"Dec",
}

var longMonthNames = []string{
	"January",
	"February",
	"March",
	"April",
	"May",
	"June",
	"July",
	"August",
	"September",
	"October",
	"November",
	"December",
}

func lookup(tab []string, val string) (int, string, error) {
	for i, v := range tab {
		if len(val) >= len(v) && val[0:len(v)] == v {
			return i, val[len(v):], nil
		}
	}
	return -1, val, fmt.Errorf("bad field value")
}

func (f *baseFormat) Print(t time.Time) string {
	const bufSize = 64
	var bs []byte
	max := len(f.format) + 10
	if max < bufSize {
		var buf [bufSize]byte
		bs = buf[:0]
	} else {
		bs = make([]byte, 0, max)
	}
	bs = f.Append(bs, t)
	return string(bs)
}

func (f *baseFormat) Append(bs []byte, t time.Time) []byte {
	for _, field := range f.fields {
		switch field.kind {
		case fieldKind_Literal:
			bs = append(bs, field.name...)
		case fieldKind_Year4:
			bs = appendYear(bs, t)
		case fieldKind_Year2:
			bs = appendInt2(bs, t.Year()%100)
		case fieldKind_Month2:
			bs = appendMonth2(bs, t)
		case fieldKind_Month3:
			bs = appendMonth3(bs, t)
		case fieldKind_Month:
			bs = appendMonth(bs, t)
		case fieldKind_Day2:
			bs = appendMonthDay(bs, t)
		case fieldKind_DaySpace:
			bs = appendDaySpace(bs, t)
		case fieldKind_Hour24:
			bs = appendHour(bs, t)
		case fieldKind_Hour12:
			bs = appendHour12(bs, t)
		case fieldKind_Minute2:
			bs = appendMinute(bs, t)
		case fieldKind_Second2:
			bs = appendSecond(bs, t)
		case fieldKind_Micro:
			bs = appendSignedInt(bs, t.Nanosecond()/1000, 6)
		case fieldKind_Nano:
			bs = appendSignedInt(bs, t.Nanosecond(), 9)
		case fieldKind_Weekday:
			bs = append(bs, longDayNames[int(t.Weekday())]...)
		case fieldKind_Weekday3:
			bs = append(bs, shortDayNames[int(t.Weekday())]...)
		case fieldKind_YearDay:
			bs = appendInt(bs, t.YearDay(), 3)
		case fieldKind_ZoneOffset:
			bs = appendZoneOffset(bs, t)
		case fieldKind_ZoneName:
			name, _ := t.Zone()
			bs = append(bs, name...)
		case fieldKind_AMPM:
			bs = appendAMPM(bs, t, false)
		case fieldKind_ampm:
			bs = appendAMPM(bs, t, true)
		}
	}
	return bs
}

func (f baseFormat) Parse(value string) (time.Time, error) {
	var bt brokenTime
	bt.month = time.January
	bt.day = 1
	bt.loc = f.loc
	if bt.loc == nil {
		bt.loc = time.Local
	}
	if err := f.parse(value, &bt); err != nil {
		return time.Time{}, err
	}
	if !validDay(bt.year, bt.month, bt.day) {
		return time.Time{}, fmt.Errorf("invalid date %04d-%02d-%02d", bt.year, bt.month, bt.day)
	}
	return time.Date(bt.year, bt.month, bt.day, bt.hour, bt.minute, bt.second, bt.nsec, bt.loc), nil
}

func isLeapYear(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}

// validDay reports whether day exists in the given month and year.
func validDay(year int, month time.Month, day int) bool {
	if day < 1 || day > 31 {
		return false
	}
	switch month {
	case time.April, time.June, time.September, time.November:
		return day <= 30
	case time.February:
		if isLeapYear(year) {
			return day <= 29
		}
		return day <= 28
	}
	return true
}

// resolveBrokenTime applies values that depend on fields parsed elsewhere:
// the 12-hour clock needs the AM/PM marker, and the day of the year needs the
// year.
func resolveBrokenTime(bt *brokenTime) error {
	if bt.hasHour12 {
		hour := bt.hour12 % 12
		if bt.hasAMPM && bt.pm {
			hour += 12
		}
		bt.hour = hour
	}
	if bt.hasYDay {
		maxYDay := 365
		if isLeapYear(bt.year) {
			maxYDay = 366
		}
		if bt.yday < 1 || bt.yday > maxYDay {
			return fmt.Errorf("invalid day of year %d: out of range [1, %d]", bt.yday, maxYDay)
		}
		t := time.Date(bt.year, time.January, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, bt.yday-1)
		bt.month, bt.day = t.Month(), t.Day()
	}
	return nil
}

func (f baseFormat) parse(value string, bt *brokenTime) error {
	var err error
	for _, field := range f.fields {
		switch field.kind {
		case fieldKind_Literal:
			value, err = parseString(field.name, value)
		case fieldKind_Year4:
			value, err = parseYear(value, bt)
		case fieldKind_Year2:
			value, err = parseYear2(value, bt)
		case fieldKind_Month2:
			value, err = parseMonth2(value, bt)
		case fieldKind_Month3:
			value, err = parseMonth3(value, bt)
		case fieldKind_Month:
			value, err = parseMonth(value, bt)
		case fieldKind_Day2:
			value, err = parseMonthDay(value, bt)
		case fieldKind_DaySpace:
			value, err = parseDaySpace(value, bt)
		case fieldKind_Hour24:
			value, err = parseHour(value, bt)
		case fieldKind_Hour12:
			value, err = parseHour12(value, bt)
		case fieldKind_Minute2:
			value, err = parseMinute(value, bt)
		case fieldKind_Second2:
			value, err = parseSecond(value, bt)
		case fieldKind_Micro:
			value, err = parseFraction("microsecond", value, 6, bt)
		case fieldKind_Nano:
			value, err = parseFraction("nanosecond", value, 9, bt)
		case fieldKind_Weekday:
			value, err = parseWeekDay(value, bt)
		case fieldKind_Weekday3:
			value, err = parseWeekDay3(value, bt)
		case fieldKind_YearDay:
			value, err = parseYearDay(value, bt)
		case fieldKind_ZoneOffset:
			value, err = parseZoneOffset(value, bt)
		case fieldKind_ZoneName:
			value, err = parseZoneName(value, bt)
		case fieldKind_AMPM, fieldKind_ampm:
			value, err = parseAMPM(value, bt)
		}
		if err != nil {
			return err
		}
	}
	if err := resolveBrokenTime(bt); err != nil {
		return err
	}
	if value != "" {
		return fmt.Errorf("unexpected trailing text %q", value)
	}
	return nil
}

// small number to string
var numBytes [100][2]byte

func init() {
	for i := 0; i < 10; i++ {
		for j := 0; j < 10; j++ {
			numBytes[i*10+j][0] = byte(i + '0')
			numBytes[i*10+j][1] = byte(j + '0')
		}
	}
}

func parseString(expected, str string) (string, error) {
	if len(str) < len(expected) || str[:len(expected)] != expected {
		return str, fmt.Errorf("mismatch: expected %q, got %q", expected, str)
	}
	return str[len(expected):], nil
}

func appendSignedInt(bs []byte, n int, width int) []byte {
	u := uint(n)
	if n < 0 {
		bs = append(bs, '-')
		u = uint(-n)
	}

	// Assemble decimal in reverse order.
	var buf [20]byte
	i := len(buf)
	for u >= 10 {
		i--
		q := u / 10
		buf[i] = byte('0' + u - q*10) // #nosec G115 -- the remainder is in [0, 9].
		u = q
	}
	i--
	buf[i] = byte('0' + u)

	// Add 0-padding.
	for w := len(buf) - i; w < width; w++ {
		bs = append(bs, '0')
	}

	return append(bs, buf[i:]...)
}

func appendInt(bs []byte, n int, width int) []byte {
	u := uint(n)

	// Assemble decimal in reverse order.
	var buf [8]byte
	i := len(buf)
	for u >= 10 {
		i--
		q := u / 10
		buf[i] = byte('0' + u - q*10) // #nosec G115 -- the remainder is in [0, 9].
		u = q
	}
	i--
	buf[i] = byte('0' + u)

	// Add 0-padding.
	for w := len(buf) - i; w < width; w++ {
		bs = append(bs, '0')
	}

	return append(bs, buf[i:]...)
}

func appendSignedInt4(bs []byte, n int) []byte {
	return appendSignedInt(bs, n, 4)
}

func appendInt2(bs []byte, n int) []byte {
	ns := numBytes[n]
	return append(bs, ns[0], ns[1])
}

// appendDaySpace appends the day of month padded with a leading space.
func appendDaySpace(bs []byte, t time.Time) []byte {
	if t.Day() < 10 {
		bs = append(bs, ' ')
	}
	return appendInt(bs, t.Day(), 1)
}

func appendHour12(bs []byte, t time.Time) []byte {
	hour := t.Hour() % 12
	if hour == 0 {
		hour = 12
	}
	return appendInt2(bs, hour)
}

func appendAMPM(bs []byte, t time.Time, lower bool) []byte {
	if t.Hour() < 12 {
		if lower {
			return append(bs, "am"...)
		}
		return append(bs, "AM"...)
	}
	if lower {
		return append(bs, "pm"...)
	}
	return append(bs, "PM"...)
}

// appendZoneOffset appends the numeric UTC offset as +HHMM or -HHMM.
func appendZoneOffset(bs []byte, t time.Time) []byte {
	_, offset := t.Zone()
	if offset < 0 {
		bs = append(bs, '-')
		offset = -offset
	} else {
		bs = append(bs, '+')
	}
	bs = appendInt2(bs, offset/3600)
	bs = appendInt2(bs, offset%3600/60)
	return bs
}

func parseYear(str string, bt *brokenTime) (string, error) {
	if len(str) < 4 {
		return str, fmt.Errorf("invalid year %q: expected 4 digits", str)
	}
	for i := 0; i < 4; i++ {
		if str[i] < '0' || str[i] > '9' {
			return str, fmt.Errorf("invalid year %q: expected 4 digits", str)
		}
	}
	n, err := strconv.Atoi(str[:4])
	if err != nil {
		return str, fmt.Errorf("invalid year %q: %w", str[:4], err)
	}
	bt.year = n
	return str[4:], nil
}

func appendYear(bs []byte, t time.Time) []byte {
	return appendSignedInt4(bs, t.Year())
}

func parseYear2(str string, bt *brokenTime) (string, error) {
	year := 0
	tail, err := parseFixedInt("year", str, 0, 99, &year)
	if err != nil {
		return str, err
	}
	// Same pivot as time.Parse: 00-68 -> 2000-2068, 69-99 -> 1969-1999.
	if year < 69 {
		year += 2000
	} else {
		year += 1900
	}
	bt.year = year
	return tail, nil
}

func parseMonth(str string, bt *brokenTime) (string, error) {
	month, tail, err := lookup(longMonthNames, str)
	if err != nil {
		return str, fmt.Errorf("invalid month name %q", str)
	}
	bt.month = time.Month(month + 1)
	return tail, nil
}

func parseMonth3(str string, bt *brokenTime) (string, error) {
	month, tail, err := lookup(shortMonthNames, str)
	if err != nil {
		return str, fmt.Errorf("invalid month name %q", str)
	}
	bt.month = time.Month(month + 1)
	return tail, nil
}

// parseFixedInt parses a zero-padded two-digit number and checks its range.
func parseFixedInt(field, str string, min, max int, value *int) (string, error) {
	if len(str) < 2 {
		return str, fmt.Errorf("invalid %s %q: expected 2 digits", field, str)
	}
	d0, d1 := str[0], str[1]
	if d0 < '0' || d0 > '9' || d1 < '0' || d1 > '9' {
		return str, fmt.Errorf("invalid %s %q: expected 2 digits", field, str)
	}
	n := int(d0-'0')*10 + int(d1-'0')
	if n < min || n > max {
		return str, fmt.Errorf("invalid %s %d: out of range [%d, %d]", field, n, min, max)
	}
	*value = n
	return str[2:], nil
}

func parseMonth2(str string, bt *brokenTime) (string, error) {
	month := 0
	tail, err := parseFixedInt("month", str, 1, 12, &month)
	if err != nil {
		return str, err
	}
	bt.month = time.Month(month)
	return tail, nil
}

func appendMonth2(bs []byte, t time.Time) []byte {
	return appendInt2(bs, int(t.Month()))
}

func appendMonth3(bs []byte, t time.Time) []byte {
	return append(bs, shortMonthNames[int(t.Month())-1]...)
}

func appendMonth(bs []byte, t time.Time) []byte {
	return append(bs, longMonthNames[int(t.Month())-1]...)
}

func parseMonthDay(str string, bt *brokenTime) (string, error) {
	return parseFixedInt("day", str, 1, 31, &bt.day)
}

func appendMonthDay(bs []byte, t time.Time) []byte {
	return appendInt2(bs, int(t.Day()))
}

// parseYearDay parses a one to three digit day of the year. The value is
// resolved into a month and day once the year is known.
func parseYearDay(str string, bt *brokenTime) (string, error) {
	i := 0
	n := 0
	for i < len(str) && i < 3 && str[i] >= '0' && str[i] <= '9' {
		n = n*10 + int(str[i]-'0')
		i++
	}
	if i == 0 {
		return str, fmt.Errorf("invalid day of year %q", str)
	}
	bt.yday = n
	bt.hasYDay = true
	return str[i:], nil
}

// parseWeekDay consumes a full weekday name. Weekday values are redundant with
// the date, so they are accepted but not used to compute the result.
func parseWeekDay(str string, bt *brokenTime) (string, error) {
	_, tail, err := lookup(longDayNames, str)
	if err != nil {
		return str, fmt.Errorf("invalid weekday name %q", str)
	}
	return tail, nil
}

func parseWeekDay3(str string, bt *brokenTime) (string, error) {
	_, tail, err := lookup(shortDayNames, str)
	if err != nil {
		return str, fmt.Errorf("invalid weekday name %q", str)
	}
	return tail, nil
}

func parseWeekDay1(str string, bt *brokenTime) (string, error) {
	return str, nil
}

func parseHour(str string, bt *brokenTime) (string, error) {
	return parseFixedInt("hour", str, 0, 23, &bt.hour)
}

func parseHour12(str string, bt *brokenTime) (string, error) {
	hour := 0
	tail, err := parseFixedInt("hour", str, 1, 12, &hour)
	if err != nil {
		return str, err
	}
	bt.hour12 = hour
	bt.hasHour12 = true
	return tail, nil
}

// parseDaySpace parses a space-padded or zero-padded day of month.
func parseDaySpace(str string, bt *brokenTime) (string, error) {
	if len(str) > 0 && str[0] == ' ' {
		str = str[1:]
	}
	if len(str) == 0 || str[0] < '0' || str[0] > '9' {
		return str, fmt.Errorf("invalid day %q: expected a number", str)
	}
	day := int(str[0] - '0')
	consumed := 1
	if len(str) >= 2 && str[1] >= '0' && str[1] <= '9' {
		day = day*10 + int(str[1]-'0')
		consumed = 2
	}
	if day < 1 || day > 31 {
		return str, fmt.Errorf("invalid day %d: out of range [1, 31]", day)
	}
	bt.day = day
	return str[consumed:], nil
}

// parseAMPM parses an AM/PM marker case-insensitively.
func parseAMPM(str string, bt *brokenTime) (string, error) {
	if len(str) < 2 {
		return str, fmt.Errorf("invalid AM/PM marker %q", str)
	}
	switch strings.ToUpper(str[:2]) {
	case "AM":
		bt.pm = false
	case "PM":
		bt.pm = true
	default:
		return str, fmt.Errorf("invalid AM/PM marker %q", str[:2])
	}
	bt.hasAMPM = true
	return str[2:], nil
}

func twoDigits(s string) (int, bool) {
	if len(s) < 2 || s[0] < '0' || s[0] > '9' || s[1] < '0' || s[1] > '9' {
		return 0, false
	}
	return int(s[0]-'0')*10 + int(s[1]-'0'), true
}

// parseZoneOffset parses +HHMM, -HHMM, +HH:MM, or -HH:MM and sets the
// location used for the rest of the value.
func parseZoneOffset(str string, bt *brokenTime) (string, error) {
	if len(str) < 5 || (str[0] != '+' && str[0] != '-') {
		return str, fmt.Errorf("invalid zone offset %q", str)
	}
	sign := str[0]
	digits := str[1:]

	var hour, minute, used int
	if len(digits) >= 5 && digits[2] == ':' {
		var ok1, ok2 bool
		hour, ok1 = twoDigits(digits[0:2])
		minute, ok2 = twoDigits(digits[3:5])
		if !ok1 || !ok2 {
			return str, fmt.Errorf("invalid zone offset %q", str)
		}
		used = 6
	} else {
		var ok1, ok2 bool
		hour, ok1 = twoDigits(digits[0:2])
		minute, ok2 = twoDigits(digits[2:4])
		if !ok1 || !ok2 {
			return str, fmt.Errorf("invalid zone offset %q", str)
		}
		used = 5
	}
	if hour > 23 || minute > 59 {
		return str, fmt.Errorf("invalid zone offset %q", str)
	}
	offset := hour*3600 + minute*60
	if sign == '-' {
		offset = -offset
	}
	bt.loc = time.FixedZone("", offset)
	return str[used:], nil
}

// parseZoneName consumes a zone abbreviation. Abbreviations cannot be mapped
// to an offset reliably, so the value is accepted but ignored.
func parseZoneName(str string, bt *brokenTime) (string, error) {
	i := 0
	for i < len(str) {
		c := str[i]
		if (c < 'A' || c > 'Z') && (c < 'a' || c > 'z') && c != '/' {
			break
		}
		i++
	}
	if i == 0 {
		return str, fmt.Errorf("invalid zone name %q", str)
	}
	return str[i:], nil
}

func appendHour(bs []byte, t time.Time) []byte {
	return appendInt2(bs, t.Hour())
}

func parseMinute(str string, bt *brokenTime) (string, error) {
	return parseFixedInt("minute", str, 0, 59, &bt.minute)
}

func appendMinute(bs []byte, t time.Time) []byte {
	return appendInt2(bs, t.Minute())
}

func parseSecond(str string, bt *brokenTime) (string, error) {
	return parseFixedInt("second", str, 0, 59, &bt.second)
}

func appendSecond(bs []byte, t time.Time) []byte {
	return appendInt2(bs, t.Second())
}

// parseFraction parses 1 to maxDigits fractional-second digits and scales them
// to nanoseconds. For example, "5" is 500ms and "123456789" is 123456789ns.
func parseFraction(field, str string, maxDigits int, bt *brokenTime) (string, error) {
	i := 0
	for i < len(str) && i < maxDigits && str[i] >= '0' && str[i] <= '9' {
		i++
	}
	if i == 0 {
		return str, fmt.Errorf("invalid %s fraction %q", field, str)
	}
	nsec := 0
	for _, c := range []byte(str[:i]) {
		nsec = nsec*10 + int(c-'0')
	}
	for j := i; j < 9; j++ {
		nsec *= 10
	}
	bt.nsec = nsec
	return str[i:], nil
}
