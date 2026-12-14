package jsval

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var floatPrefix = regexp.MustCompile(`^[+-]?(?:[0-9]+\.?[0-9]*|\.[0-9]+)(?:[eE][+-]?[0-9]+)?`)

// ParseFloat is JS parseFloat(string).
func ParseFloat(s string) float64 {
	s = TrimLeft(s)
	for _, inf := range []string{"Infinity", "+Infinity", "-Infinity"} {
		if strings.HasPrefix(s, inf) {
			if inf[0] == '-' {
				return math.Inf(-1)
			}
			return math.Inf(1)
		}
	}
	m := floatPrefix.FindString(s)
	if m == "" {
		return math.NaN()
	}
	f, _ := strconv.ParseFloat(m, 64) // out of range gives +-Inf, as in JS
	return f
}

// ParseInt is JS parseInt(string, radix); radix 0 means "10, or 16 after a 0x prefix".
func ParseInt(s string, radix int32) float64 {
	s = TrimLeft(s)
	neg := false
	if s != "" && (s[0] == '+' || s[0] == '-') {
		neg = s[0] == '-'
		s = s[1:]
	}
	strip := true
	if radix != 0 {
		if radix < 2 || radix > 36 {
			return math.NaN()
		}
		if radix != 16 {
			strip = false
		}
	} else {
		radix = 10
	}
	if strip && len(s) >= 2 && s[0] == '0' && (s[1] == 'x' || s[1] == 'X') {
		s = s[2:]
		radix = 16
	}
	end := 0
	for end < len(s) {
		c := s[end]
		var d int32
		switch {
		case c >= '0' && c <= '9':
			d = int32(c - '0')
		case c >= 'a' && c <= 'z':
			d = int32(c-'a') + 10
		case c >= 'A' && c <= 'Z':
			d = int32(c-'A') + 10
		default:
			d = 99
		}
		if d >= radix {
			break
		}
		end++
	}
	if end == 0 {
		return math.NaN()
	}
	digits := s[:end]
	var v float64
	if radix == 10 {
		v, _ = strconv.ParseFloat(digits, 64)
	} else {
		for i := 0; i < len(digits); i++ {
			c := digits[i]
			var d float64
			switch {
			case c >= '0' && c <= '9':
				d = float64(c - '0')
			case c >= 'a' && c <= 'z':
				d = float64(c-'a') + 10
			default:
				d = float64(c-'A') + 10
			}
			v = v*float64(radix) + d
		}
	}
	if neg {
		return -v
	}
	return v
}

var isoDate = regexp.MustCompile(`^([+-][0-9]{6}|[0-9]{4})(?:-([0-9]{2})(?:-([0-9]{2}))?)?(?:T([0-9]{2}):([0-9]{2})(?::([0-9]{2})(?:\.([0-9]+))?)?(Z|[+-][0-9]{2}:[0-9]{2})?)?$`)

// ParseDate is Date.parse for the ES5 ISO format (the only one ported): date-only forms are UTC, date-time
// forms without an offset are in local. It returns milliseconds since the epoch.
func ParseDate(s string) (float64, bool) {
	m := isoDate.FindStringSubmatch(s)
	if m == nil {
		return parseLegacyDate(s)
	}
	num := func(i, def int) int {
		if m[i] == "" {
			return def
		}
		n, _ := strconv.Atoi(m[i])
		return n
	}
	year := num(1, 0)
	if m[1][0] == '-' && year == 0 {
		return 0, false // -000000 is invalid
	}
	month, day := num(2, 1), num(3, 1)
	hour, min, sec := num(4, 0), num(5, 0), num(6, 0)
	ms := 0
	if m[7] != "" {
		frac := (m[7] + "00")[:3]
		ms, _ = strconv.Atoi(frac)
	}
	if month < 1 || month > 12 || day < 1 || day > 31 || min > 59 || sec > 59 || hour > 24 || (hour == 24 && (min != 0 || sec != 0 || ms != 0)) {
		return 0, false
	}
	loc := time.UTC
	if m[4] != "" && m[8] == "" {
		loc = time.Local
	}
	if m[8] != "" && m[8] != "Z" {
		oh, _ := strconv.Atoi(m[8][1:3])
		om, _ := strconv.Atoi(m[8][4:6])
		if oh > 23 || om > 59 {
			return 0, false
		}
		off := (oh*60 + om) * 60
		if m[8][0] == '-' {
			off = -off
		}
		loc = time.FixedZone("", off)
	}
	if dim := daysIn(year, month); day > dim {
		return 0, false
	}
	t := time.Date(year, time.Month(month), day, hour, min, sec, ms*1e6, loc)
	return float64(t.UnixMilli()), true
}

func daysIn(year, month int) int {
	return time.Date(year, time.Month(month)+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

var legacyDate = regexp.MustCompile(`^([0-9]{1,2})/([0-9]{1,2})/([0-9]{4})$`)

// parseLegacyDate handles V8's fallback M/D/YYYY form, read as local midnight.
func parseLegacyDate(s string) (float64, bool) {
	m := legacyDate.FindStringSubmatch(s)
	if m == nil {
		return 0, false
	}
	month, _ := strconv.Atoi(m[1])
	day, _ := strconv.Atoi(m[2])
	year, _ := strconv.Atoi(m[3])
	if month < 1 || month > 12 || day < 1 || day > daysIn(year, month) {
		return 0, false
	}
	return float64(time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.Local).UnixMilli()), true
}
