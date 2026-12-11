// Package lib_isean ports src/lib/isEAN.js.
package lib_isean

import (
	"validator/jsre"
	"validator/lib_util_assertString"
)

var validEanRegex = jsre.New(`^(\d{8}|\d{13}|\d{14})$`, "")

func weight(length, index int) int {
	if length == 8 || length == 14 {
		if index%2 == 0 {
			return 3
		}
		return 1
	}
	if index%2 == 0 {
		return 1
	}
	return 3
}

// IsEAN reports whether str is an EAN-8, EAN-13 or EAN-14 with a valid check digit.
func IsEAN(str any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	if !validEanRegex.Test(s) {
		return false, nil
	}
	checksum := 0
	for i := 0; i < len(s)-1; i++ {
		checksum += int(s[i]-'0') * weight(len(s), i)
	}
	check := 10 - checksum%10
	if check >= 10 {
		check = 0
	}
	return int(s[len(s)-1]-'0') == check, nil
}
