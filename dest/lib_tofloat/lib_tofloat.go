// Package lib_tofloat ports src/lib/toFloat.js.
package lib_tofloat

import (
	"math"

	"validator/jsval"
	"validator/lib_isfloat"
)

// ToFloat is parseFloat(str) when str is a valid float, else NaN.
func ToFloat(str any) (float64, error) {
	ok, err := lib_isfloat.IsFloat(str)
	if err != nil {
		return 0, err
	}
	if !ok {
		return math.NaN(), nil
	}
	return jsval.ParseFloat(str.(string)), nil
}
