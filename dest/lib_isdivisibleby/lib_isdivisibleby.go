// Package lib_isdivisibleby ports src/lib/isDivisibleBy.js.
package lib_isdivisibleby

import (
	"math"

	"validator/jsval"
	"validator/lib_tofloat"
	"validator/lib_util_assertString"
)

// IsDivisibleBy is `toFloat(str) % parseInt(num, 10) === 0`; num is whatever was passed (undefined when absent).
func IsDivisibleBy(str any, num ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	f, err := lib_tofloat.ToFloat(str)
	if err != nil {
		return false, err
	}
	n := "undefined"
	if len(num) > 0 {
		n = jsval.ToString(num[0])
	}
	return math.Mod(f, jsval.ParseInt(n, 10)) == 0, nil
}
