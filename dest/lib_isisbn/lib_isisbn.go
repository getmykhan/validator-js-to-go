// Package lib_isisbn ports src/lib/isISBN.js.
package lib_isisbn

import (
	"validator/jsopt"
	"validator/jsre"
	"validator/jsval"
	"validator/lib_util_assertString"
)

var possibleIsbn10 = jsre.New(`^(?:[0-9]{9}X|[0-9]{10})$`, "")
var possibleIsbn13 = jsre.New(`^(?:[0-9]{13})$`, "")
var separators = jsre.New(`[\s-]+`, "")

func digit(c byte) int { return int(c - '0') }

// IsISBN ports isISBN(isbn, options): options is a version (10 or 13) or an object holding version.
func IsISBN(isbn any, rest ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(isbn); err != nil {
		return false, err
	}
	var options any = jsval.Undef
	if len(rest) > 0 {
		options = rest[0]
	}
	v := jsopt.Prop(options, "version")
	if !jsopt.Truthy(v) {
		v = options
	}
	if !jsopt.Truthy(v) {
		if ok, err := IsISBN(isbn, map[string]any{"version": float64(10)}); ok || err != nil {
			return ok, err
		}
		return IsISBN(isbn, map[string]any{"version": float64(13)})
	}
	s := separators.ReplaceAll(isbn.(string), "")
	switch jsval.ToString(v) {
	case "10":
		if !possibleIsbn10.Test(s) {
			return false, nil
		}
		checksum := 0
		for i := 0; i < 9; i++ {
			checksum += (i + 1) * digit(s[i])
		}
		if s[9] == 'X' {
			checksum += 100
		} else {
			checksum += 10 * digit(s[9])
		}
		return checksum%11 == 0, nil
	case "13":
		if !possibleIsbn13.Test(s) {
			return false, nil
		}
		factor := [2]int{1, 3}
		checksum := 0
		for i := 0; i < 12; i++ {
			checksum += factor[i%2] * digit(s[i])
		}
		return digit(s[12])-(10-checksum%10)%10 == 0, nil
	}
	return false, nil
}
