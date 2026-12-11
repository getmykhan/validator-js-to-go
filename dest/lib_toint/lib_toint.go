// Package lib_toint ports src/lib/toInt.js.
package lib_toint

import (
	"math"

	"validator/jsopt"
	"validator/jsval"
	"validator/lib_util_assertString"
)

func toInt32(f float64) int32 {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0
	}
	return int32(uint32(int64(math.Mod(math.Trunc(f), 4294967296))))
}

// ToInt is parseInt(str, radix || 10).
func ToInt(str any, radix ...any) (float64, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return 0, err
	}
	r := int32(10)
	if len(radix) > 0 && jsopt.Truthy(radix[0]) {
		r = toInt32(jsval.ToNumber(radix[0]))
	}
	return jsval.ParseInt(str.(string), r), nil
}
