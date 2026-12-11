// Package lib_islength ports src/lib/isLength.js.
package lib_islength

import (
	"validator/jserr"
	"validator/jsopt"
	"validator/jsval"
	"validator/lib_util_assertString"
)

// IsLength ports isLength(str, options) and the legacy isLength(str, min, max).
// The length counts UTF-16 units, minus one per surrogate pair and one per variation selector FE0E/FE0F that follows a non-selector unit.
func IsLength(str any, opts ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	var min, max any
	var discrete []any
	hasDiscrete := false
	o := jsopt.Get(opts, 0)
	if jsopt.IsObject(o) {
		if o == nil {
			return false, jserr.TypeError{Msg: "Cannot read properties of null"}
		}
		min = float64(0)
		if m := jsopt.Prop(o, "min"); jsopt.Truthy(m) {
			min = m
		}
		max = jsopt.Prop(o, "max")
		discrete, hasDiscrete = jsopt.Prop(o, "discreteLengths").([]any)
	} else {
		min = float64(0)
		if jsopt.Truthy(o) {
			min = o
		}
		max = jsopt.Get(opts, 1)
	}
	n := jsval.Len(s)
	prevPlain := false
	for _, r := range s {
		sel := r == 0xFE0F || r == 0xFE0E
		if r >= 0x10000 || (sel && prevPlain) {
			n--
		}
		prevPlain = !sel
	}
	f := float64(n)
	inside := f >= jsval.ToNumber(min) && (max == jsval.Undef || f <= jsval.ToNumber(max))
	if inside && hasDiscrete {
		for _, d := range discrete {
			if x, ok := d.(float64); ok && x == f {
				return true, nil
			}
		}
		return false, nil
	}
	return inside, nil
}
