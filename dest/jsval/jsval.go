// Package jsval holds helpers that mimic JavaScript value semantics for the ports.
// A JS value is one of: nil (null/undefined), bool, float64, string, []any, map[string]any.
package jsval

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf16"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// NumberToString is JS String(number).
func NumberToString(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NaN"
	case f == 0:
		return "0"
	case math.IsInf(f, 1):
		return "Infinity"
	case math.IsInf(f, -1):
		return "-Infinity"
	}
	sign := ""
	if f < 0 {
		sign = "-"
		f = -f
	}
	e := strconv.FormatFloat(f, 'e', -1, 64) // d.ddde±XX
	mant, expS, _ := strings.Cut(e, "e")
	exp, _ := strconv.Atoi(expS)
	digits := strings.Replace(mant, ".", "", 1)
	k := len(digits)
	n := exp + 1
	switch {
	case k <= n && n <= 21:
		return sign + digits + strings.Repeat("0", n-k)
	case 0 < n && n <= 21:
		return sign + digits[:n] + "." + digits[n:]
	case -6 < n && n <= 0:
		return sign + "0." + strings.Repeat("0", -n) + digits
	}
	es := strconv.Itoa(n - 1)
	if n-1 >= 0 {
		es = "+" + es
	}
	if k == 1 {
		return sign + digits + "e" + es
	}
	return sign + digits[:1] + "." + digits[1:] + "e" + es
}

// ToString is JS String(v) for a JSON-shaped value (arrays join with commas, null inside arrays is empty).
func ToString(v any) string {
	switch t := v.(type) {
	case nil:
		return "null"
	case bool:
		if t {
			return "true"
		}
		return "false"
	case float64:
		return NumberToString(t)
	case string:
		return t
	case []any:
		parts := make([]string, len(t))
		for i, x := range t {
			if x != nil {
				parts[i] = ToString(x)
			}
		}
		return strings.Join(parts, ",")
	}
	return "[object Object]"
}

type undef struct{}

// Undef stands for JS undefined where a value slot must tell it apart from null (nil).
var Undef any = undef{}

// ToNumber is JS Number(v) for a JSON-shaped value (undefined gives NaN, null 0).
func ToNumber(v any) float64 {
	switch t := v.(type) {
	case nil:
		return 0
	case bool:
		if t {
			return 1
		}
		return 0
	case float64:
		return t
	case string:
		s := Trim(t)
		if s == "" {
			return 0
		}
		f, err := strconv.ParseFloat(s, 64)
		if err != nil || strings.ContainsAny(s, "_xXpP") || strings.EqualFold(s, "inf") || strings.EqualFold(s, "infinity") || strings.EqualFold(s, "nan") {
			if s == "Infinity" || s == "+Infinity" {
				return math.Inf(1)
			}
			if s == "-Infinity" {
				return math.Inf(-1)
			}
			return math.NaN()
		}
		return f
	case []any:
		return ToNumber(ToString(t))
	}
	return math.NaN()
}

// Len is JS string .length: the count of UTF-16 code units.
func Len(s string) int {
	n := 0
	for _, r := range s {
		if r >= 0x10000 {
			n += 2
		} else {
			n++
		}
	}
	return n
}

// UTF16 returns the UTF-16 code units of s.
func UTF16(s string) []uint16 { return utf16.Encode([]rune(s)) }

// IsSpace is the JS WhiteSpace plus LineTerminator set (what \s and String.prototype.trim use).
func IsSpace(r rune) bool {
	switch r {
	case 9, 10, 11, 12, 13, 32, 0xA0, 0x1680, 0x2028, 0x2029, 0x202F, 0x205F, 0x3000, 0xFEFF:
		return true
	}
	return r >= 0x2000 && r <= 0x200A
}

// Trim, TrimLeft and TrimRight are String.prototype.trim, trimStart and trimEnd.
func Trim(s string) string      { return strings.TrimFunc(s, IsSpace) }
func TrimLeft(s string) string  { return strings.TrimLeftFunc(s, IsSpace) }
func TrimRight(s string) string { return strings.TrimRightFunc(s, IsSpace) }

// ToLower and ToUpper use full Unicode case mapping, like toLowerCase and toUpperCase (final sigma, ß to SS).
func ToLower(s string) string { return cases.Lower(language.Und).String(s) }
func ToUpper(s string) string { return cases.Upper(language.Und).String(s) }
