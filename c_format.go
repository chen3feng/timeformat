package timeformat

import "time"

// CFormat represents a C strftime-style date time format.
type CFormat struct {
	baseFormat
}

// C returns a C strftime-style time format. Parse uses time.Local for values
// that do not contain a zone offset.
func C(format string) Format {
	return CInLocation(nil, format)
}

// CInLocation is like C but parses values without a zone offset in loc.
// A nil loc means time.Local.
func CInLocation(loc *time.Location, format string) Format {
	f := CFormat{}
	f.init(format)
	f.loc = loc
	return &f
}

func (f *CFormat) init(format string) {
	f.format = format
	start := 0
	for i := 0; i < len(format); i++ {
		if format[i] != '%' {
			continue
		}
		if start < i {
			f.appendStringFormat(format[start:i])
		}
		if i+1 >= len(format) {
			// A trailing '%' has no specifier and is kept literally.
			f.appendStringFormat("%")
			start = i + 1
			break
		}
		i++
		switch format[i] {
		case 'Y':
			f.appendField(fieldKind_Year4, "year")
		case 'y':
			f.appendField(fieldKind_Year2, "year2")
		case 'm':
			f.appendField(fieldKind_Month2, "month2")
		case 'b', 'h':
			f.appendField(fieldKind_Month3, "month3")
		case 'B':
			f.appendField(fieldKind_Month, "month")
		case 'd':
			f.appendField(fieldKind_Day2, "day")
		case 'e':
			f.appendField(fieldKind_DaySpace, "day_space")
		case 'H':
			f.appendField(fieldKind_Hour24, "hour")
		case 'I':
			f.appendField(fieldKind_Hour12, "hour12")
		case 'M':
			f.appendField(fieldKind_Minute2, "minute2")
		case 'S':
			f.appendField(fieldKind_Second2, "second2")
		case 'f':
			f.appendField(fieldKind_Micro, "microsecond")
		case 'N':
			f.appendField(fieldKind_Nano, "nanosecond")
		case 'a':
			f.appendField(fieldKind_Weekday3, "weekday")
		case 'A':
			f.appendField(fieldKind_Weekday, "weekday")
		case 'j':
			f.appendField(fieldKind_YearDay, "yearday")
		case 'z':
			f.appendField(fieldKind_ZoneOffset, "zone")
		case 'Z':
			f.appendField(fieldKind_ZoneName, "zone_name")
		case 'p':
			f.appendField(fieldKind_AMPM, "ampm")
		case 'P':
			f.appendField(fieldKind_ampm, "ampm")
		case '%':
			f.appendStringFormat("%")
		case 'n':
			f.appendStringFormat("\n")
		case 't':
			f.appendStringFormat("\t")
		case 'F':
			f.appendField(fieldKind_Year4, "year")
			f.appendStringFormat("-")
			f.appendField(fieldKind_Month2, "month2")
			f.appendStringFormat("-")
			f.appendField(fieldKind_Day2, "day")
		case 'T':
			f.appendField(fieldKind_Hour24, "hour")
			f.appendStringFormat(":")
			f.appendField(fieldKind_Minute2, "minute2")
			f.appendStringFormat(":")
			f.appendField(fieldKind_Second2, "second2")
		case 'R':
			f.appendField(fieldKind_Hour24, "hour")
			f.appendStringFormat(":")
			f.appendField(fieldKind_Minute2, "minute2")
		case 'D':
			f.appendField(fieldKind_Month2, "month2")
			f.appendStringFormat("/")
			f.appendField(fieldKind_Day2, "day")
			f.appendStringFormat("/")
			f.appendField(fieldKind_Year2, "year2")
		case 'r':
			f.appendField(fieldKind_Hour12, "hour12")
			f.appendStringFormat(":")
			f.appendField(fieldKind_Minute2, "minute2")
			f.appendStringFormat(":")
			f.appendField(fieldKind_Second2, "second2")
			f.appendStringFormat(" ")
			f.appendField(fieldKind_AMPM, "ampm")
		default:
			// Unknown specifiers are preserved literally, including the '%'.
			f.appendStringFormat(format[i-1 : i+1])
		}
		start = i + 1
	}
	if start < len(format) {
		f.appendStringFormat(format[start:])
	}
}

func (f *CFormat) appendField(kind fieldKind, name string) {
	f.fields = append(f.fields, fieldSpec{kind, name})
}

func (f *CFormat) appendStringFormat(s string) {
	if s == "" {
		return
	}
	f.fields = append(f.fields, fieldSpec{fieldKind_Literal, s})
}
