// Package lib_isfloat ports src/lib/isFloat.js.
package lib_isfloat

import (
	"strings"

	"validator/jsopt"
	"validator/jsre"
	"validator/jsval"
	"validator/lib_alpha"
	"validator/lib_util_assertString"
)

// bound reports whether `value op options[key]` holds, or true when the key is absent or null/undefined.
func bound(value float64, o map[string]any, key string, op func(a, b float64) bool) bool {
	v, has := o[key]
	if !has || v == nil {
		return true
	}
	return op(value, jsval.ToNumber(v))
}

// IsFloat ports isFloat(str, options) with locale, min, max, lt and gt.
func IsFloat(str any, opts ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	var o map[string]any
	if v := jsopt.Get(opts, 0); jsopt.Truthy(v) {
		o, _ = v.(map[string]any)
	}
	sep := `\.`
	if l := o["locale"]; jsopt.Truthy(l) {
		if d, ok := lib_alpha.Decimal[jsval.ToString(l)]; ok {
			sep = `\` + d
		} else {
			sep = "undefined" // `\undefined` is the letters "undefined" in a non-unicode JS pattern
		}
	}
	re := jsre.New(`^(?:[-+])?(?:[0-9]+)?(?:`+sep+`[0-9]*)?(?:[eE][\+\-]?(?:[0-9]+))?$`, "")
	if s == "" || s == "." || s == "," || s == "-" || s == "+" {
		return false, nil
	}
	value := jsval.ParseFloat(strings.Replace(s, ",", ".", 1))
	return re.Test(s) &&
		bound(value, o, "min", func(a, b float64) bool { return a >= b }) &&
		bound(value, o, "max", func(a, b float64) bool { return a <= b }) &&
		bound(value, o, "lt", func(a, b float64) bool { return a < b }) &&
		bound(value, o, "gt", func(a, b float64) bool { return a > b }), nil
}
