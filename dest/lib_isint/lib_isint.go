// Package lib_isint ports src/lib/isInt.js.
package lib_isint

import (
	"validator/jsopt"
	"validator/jsre"
	"validator/jsval"
	"validator/lib_util_assertString"
)

var intStrict = jsre.New(`^(?:[-+]?(?:0|[1-9][0-9]*))$`, "")
var intLeadingZeroes = jsre.New(`^[-+]?[0-9]+$`, "")

// bound reports whether `str op options[key]` holds, or true when the key is absent or null/undefined.
// A string bound compares as text, anything else as numbers.
func bound(s string, o map[string]any, key string, op func(cmp float64) bool, opStr func(cmp int) bool) bool {
	v, has := o[key]
	if !has || v == nil {
		return true
	}
	if t, ok := v.(string); ok {
		a, b := jsval.UTF16(s), jsval.UTF16(t)
		c := 0
		for i := 0; i < len(a) && i < len(b) && c == 0; i++ {
			switch {
			case a[i] < b[i]:
				c = -1
			case a[i] > b[i]:
				c = 1
			}
		}
		if c == 0 {
			c = len(a) - len(b)
		}
		return opStr(c)
	}
	n, m := jsval.ToNumber(s), jsval.ToNumber(v)
	if n != n || m != m {
		return false
	}
	return op(n-m) || (n == m && op(0))
}

// IsInt ports isInt(str, options) with min, max, lt, gt and allow_leading_zeroes.
func IsInt(str any, opts ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	var o map[string]any
	if v := jsopt.Get(opts, 0); jsopt.Truthy(v) {
		o, _ = v.(map[string]any)
	}
	re := intLeadingZeroes
	if v, ok := o["allow_leading_zeroes"]; ok && v == false {
		re = intStrict
	}
	return re.Test(s) &&
		bound(s, o, "min", func(d float64) bool { return d >= 0 }, func(c int) bool { return c >= 0 }) &&
		bound(s, o, "max", func(d float64) bool { return d <= 0 }, func(c int) bool { return c <= 0 }) &&
		bound(s, o, "lt", func(d float64) bool { return d < 0 }, func(c int) bool { return c < 0 }) &&
		bound(s, o, "gt", func(d float64) bool { return d > 0 }, func(c int) bool { return c > 0 }), nil
}
