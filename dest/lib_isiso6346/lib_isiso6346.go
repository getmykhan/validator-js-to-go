// Package lib_isiso6346 ports src/lib/isISO6346.js.
package lib_isiso6346

import (
	"validator/jsre"
	"validator/jsval"
	"validator/lib_util_assertString"
)

var isISO6346Str = jsre.New(`^[A-Z]{3}(U[0-9]{7})|([J,Z][0-9]{6,7})$`, "")

// numberOfUnit is Number(c) for one UTF-16 unit: its value for a digit, 0 for whitespace, NaN (-1) otherwise.
func numberOfUnit(c rune) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case jsval.IsSpace(c):
		return 0
	}
	return -1
}

// IsISO6346 reports whether str is an ISO 6346 freight container identifier (11 characters with check digit).
func IsISO6346(str any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := jsval.ToUpper(str.(string))
	if !isISO6346Str.Test(s) {
		return false, nil
	}
	u := jsre.Units(s)
	if len(u) != 11 {
		return true, nil
	}
	sum := 0
	for i := 0; i < 10; i++ {
		c := u[i]
		if c >= '0' && c <= '9' {
			sum += int(c-'0') << i
			continue
		}
		letter := int(c) - 55
		var converted int
		switch {
		case letter < 11:
			converted = letter
		case letter <= 20:
			converted = 12 + letter%11
		case letter <= 30:
			converted = 23 + letter%21
		default:
			converted = 34 + letter%31
		}
		sum += converted << i
	}
	check := sum % 11
	if check == 10 {
		check = 0
	}
	return numberOfUnit(u[10]) == check, nil
}

// IsFreightContainerID is the same function under its other exported name.
func IsFreightContainerID(str any) (bool, error) { return IsISO6346(str) }
