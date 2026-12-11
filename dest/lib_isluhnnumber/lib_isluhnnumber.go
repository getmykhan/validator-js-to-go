// Package lib_isluhnnumber ports src/lib/isLuhnNumber.js.
package lib_isluhnnumber

import (
	"validator/jsre"
	"validator/lib_util_assertString"
)

var separators = jsre.New(`[- ]+`, "")

// IsLuhnNumber reports whether str, without dashes and spaces, is a non-empty Luhn-valid digit string.
// Any other character makes the JS sum NaN.
func IsLuhnNumber(str any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	sanitized := []rune(separators.ReplaceAll(str.(string), ""))
	sum := 0
	double := false
	for i := len(sanitized) - 1; i >= 0; i-- {
		c := sanitized[i]
		if c < '0' || c > '9' {
			return false, nil
		}
		n := int(c - '0')
		if double {
			n *= 2
			if n >= 10 {
				sum += n%10 + 1
			} else {
				sum += n
			}
		} else {
			sum += n
		}
		double = !double
	}
	return sum%10 == 0 && len(sanitized) > 0, nil
}
