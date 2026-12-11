// Package lib_isdate ports src/lib/isDate.js.
package lib_isdate

import (
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"validator/jserr"
	"validator/jsval"
)

var formatRe = regexp.MustCompile(`(?i)(^(y{4}|y{2})[./-](m{1,2})[./-](d{1,2})$)|(^(m{1,2})[./-](d{1,2})[./-]((y{4}|y{2})$))|(^(d{1,2})[./-](m{1,2})[./-]((y{4}|y{2})$))`)

func truthy(v any) bool {
	switch t := v.(type) {
	case nil:
		return false
	case bool:
		return t
	case float64:
		return t != 0 && t == t
	case string:
		return t != ""
	}
	return true
}

func typeErr(msg string) error { return jserr.TypeError{Msg: msg} }

// jsSplit is String.prototype.split with a string separator (nil separator: whole string).
func jsSplit(s string, sep *string) []string {
	if sep == nil {
		return []string{s}
	}
	if *sep == "" {
		u := jsval.UTF16(s)
		out := make([]string, len(u))
		for i := range u {
			out[i] = string(utf16.Decode(u[i : i+1]))
		}
		return out
	}
	return strings.Split(s, *sep)
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// IsDate ports isDate(input, options). options is a string (old format API), a map, a []any (treated as
// an object), or nil for JS null. An omitted options argument is passed as an empty map.
func IsDate(input any, options any) (bool, error) {
	var delimiters any = []any{"/", "-"}
	var strict any = false
	var fmtVal any = "YYYY/MM/DD"
	switch o := options.(type) {
	case string:
		fmtVal = o
	case map[string]any:
		if v, ok := o["format"]; ok {
			fmtVal = v
		}
		if v, ok := o["delimiters"]; ok {
			delimiters = v
		}
		if v, ok := o["strictMode"]; ok {
			strict = v
		}
	case []any:
	case nil:
		return false, typeErr("Cannot read properties of null")
	default:
		return false, typeErr("Cannot create property on primitive")
	}
	strictMode := truthy(strict)
	fs, fmtIsStr := fmtVal.(string)
	str, inIsStr := input.(string)
	if !(inIsStr && fmtIsStr && formatRe.MatchString(fs)) {
		return false, nil
	}
	ds, ok := delimiters.([]any)
	if !ok {
		return false, typeErr("options.delimiters.find is not a function")
	}
	if strictMode && jsval.Len(str) != jsval.Len(fs) {
		return false, nil
	}
	var formatDelim *string
	for _, d := range ds {
		s, _ := d.(string)
		if strings.Contains(fs, s) {
			formatDelim = &s
			break
		}
	}
	dateDelim := formatDelim
	if !strictMode {
		dateDelim = nil
		for _, d := range ds {
			s, _ := d.(string)
			if strings.Contains(str, s) {
				dateDelim = &s
				break
			}
		}
	}
	dw := jsSplit(str, dateDelim)
	fw := jsSplit(strings.ToLower(fs), formatDelim)
	n := len(dw)
	if len(fw) > n {
		n = len(fw)
	}
	obj := map[byte]string{}
	for i := 0; i < n; i++ {
		if i >= len(dw) || i >= len(fw) || dw[i] == "" || fw[i] == "" || jsval.Len(dw[i]) != jsval.Len(fw[i]) {
			return false, nil
		}
		obj[fw[i][0]] = dw[i]
	}
	y, ok := obj['y']
	if !ok {
		return false, typeErr("Cannot read properties of undefined")
	}
	if strings.HasPrefix(y, "-") {
		return false, nil
	}
	fullYear := y
	if jsval.Len(y) == 2 {
		if !allDigits(y) {
			return false, nil
		}
		p, _ := strconv.Atoi(y)
		if p < time.Now().Year()%100 {
			fullYear = "20" + y
		} else {
			fullYear = "19" + y
		}
	}
	m, ok := obj['m']
	if !ok {
		return false, typeErr("Cannot read properties of undefined")
	}
	if jsval.Len(m) == 1 {
		m = "0" + m
	}
	d, ok := obj['d']
	if !ok {
		return false, typeErr("Cannot read properties of undefined")
	}
	day := d
	if jsval.Len(d) == 1 {
		day = "0" + d
	}
	if len(fullYear) != 4 || len(m) != 2 || len(day) != 2 || !allDigits(fullYear) || !allDigits(m) || !allDigits(day) {
		return false, nil
	}
	yy, _ := strconv.Atoi(fullYear)
	mm, _ := strconv.Atoi(m)
	dd, _ := strconv.Atoi(day)
	if mm < 1 || mm > 12 || dd < 1 {
		return false, nil
	}
	return dd <= daysIn(yy, mm), nil
}

func daysIn(y, m int) int {
	switch m {
	case 2:
		if y%4 == 0 && (y%100 != 0 || y%400 == 0) {
			return 29
		}
		return 28
	case 4, 6, 9, 11:
		return 30
	}
	return 31
}
