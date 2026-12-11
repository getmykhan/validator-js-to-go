// Package lib_isisin ports src/lib/isISIN.js.
package lib_isisin

import (
	"validator/jsre"
	"validator/lib_util_assertString"
)

var isin = jsre.New(`^[A-Z]{2}[0-9A-Z]{9}[0-9]$`, "")

// IsISIN reports whether str is a valid International Securities Identification Number.
func IsISIN(str any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	if !isin.Test(s) {
		return false, nil
	}
	double := true
	sum := 0
	add := func(d int) {
		if double {
			if d >= 5 {
				sum += 1 + (d-5)*2
			} else {
				sum += d * 2
			}
		} else {
			sum += d
		}
		double = !double
	}
	for i := len(s) - 2; i >= 0; i-- {
		if s[i] >= 'A' && s[i] <= 'Z' {
			value := int(s[i]) - 55
			add(value % 10)
			add(value / 10)
		} else {
			add(int(s[i] - '0'))
		}
	}
	check := (sum+9)/10*10 - sum
	return int(s[len(s)-1]-'0') == check, nil
}
