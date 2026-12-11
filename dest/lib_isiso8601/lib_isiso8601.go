// Package lib_isiso8601 ports src/lib/isISO8601.js.
package lib_isiso8601

import (
	"time"

	"validator/jserr"
	"validator/jsopt"
	"validator/jsre"
	"validator/jsval"
	"validator/lib_util_assertString"
)

var iso8601 = jsre.New(`^([\+-]?\d{4}(?!\d{2}\b))((-?)((0[1-9]|1[0-2])(\3([12]\d|0[1-9]|3[01]))?|W(0[1-9]|[1-4]\d|5[0-3])(-?[1-7])?|(00[1-9]|0[1-9]\d|[12]\d{2}|3([0-5]\d|6[0-6])))([T\s]((([01]\d|2[0-3])((:?)[0-5]\d)?|24:?00)([\.,]\d+(?!:))?)?(\17[0-5]\d([\.,]\d+)?)?([zZ]|([\+-])([01]\d|2[0-3]):?([0-5]\d)?)?)?)?$`, "")
var iso8601StrictSeparator = jsre.New(`^([\+-]?\d{4}(?!\d{2}\b))((-?)((0[1-9]|1[0-2])(\3([12]\d|0[1-9]|3[01]))?|W(0[1-9]|[1-4]\d|5[0-3])(-?[1-7])?|(00[1-9]|0[1-9]\d|[12]\d{2}|3([0-5]\d|6[0-6])))([T]((([01]\d|2[0-3])((:?)[0-5]\d)?|24:?00)([\.,]\d+(?!:))?)?(\17[0-5]\d([\.,]\d+)?)?([zZ]|([\+-])([01]\d|2[0-3]):?([0-5]\d)?)?)?)?$`, "")
var ordinal = jsre.New(`^(\d{4})-?(\d{3})([ T]{1}\.*|$)`, "")
var dateParts = jsre.New(`(\d{4})-?(\d{0,2})-?(\d*)`, "")

func num(s string) int { return int(jsval.ToNumber(s)) }

func isValidDate(str string) bool {
	if m := ordinal.Exec(str); m != nil {
		year, day := num(m.Groups[1]), num(m.Groups[2])
		if (year%4 == 0 && year%100 != 0) || year%400 == 0 {
			return day <= 366
		}
		return day <= 365
	}
	m := dateParts.Exec(str)
	year, month, day := num(m.Groups[1]), num(m.Groups[2]), num(m.Groups[3])
	if month != 0 && day != 0 {
		if month > 12 {
			return false
		}
		d := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
		return d.Year() == year && int(d.Month()) == month && d.Day() == day
	}
	return true
}

// IsISO8601 ports isISO8601(str, options = {}) with strictSeparator and strict (reject impossible calendar dates).
func IsISO8601(str any, rest ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	var options any = map[string]any{}
	if len(rest) > 0 {
		options = rest[0]
	}
	if options == nil {
		return false, jserr.TypeError{Msg: "Cannot read properties of null (reading 'strictSeparator')"}
	}
	re := iso8601
	if jsopt.Truthy(jsopt.Prop(options, "strictSeparator")) {
		re = iso8601StrictSeparator
	}
	check := re.Test(s)
	if check && jsopt.Truthy(jsopt.Prop(options, "strict")) {
		return isValidDate(s), nil
	}
	return check, nil
}
