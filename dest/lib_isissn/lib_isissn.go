// Package lib_isissn ports src/lib/isISSN.js.
package lib_isissn

import (
	"strings"

	"validator/jserr"
	"validator/jsopt"
	"validator/jsre"
	"validator/lib_util_assertString"
)

// IsISSN ports isISSN(str, options = {}) with require_hyphen and case_sensitive.
func IsISSN(str any, rest ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	var options any = map[string]any{}
	if len(rest) > 0 {
		options = rest[0]
	}
	if options == nil {
		return false, jserr.TypeError{Msg: "Cannot read properties of null (reading 'require_hyphen')"}
	}
	pattern := `^\d{4}-?\d{3}[\dX]$`
	if jsopt.Truthy(jsopt.Prop(options, "require_hyphen")) {
		pattern = `^\d{4}-\d{3}[\dX]$`
	}
	flags := "i"
	if jsopt.Truthy(jsopt.Prop(options, "case_sensitive")) {
		flags = ""
	}
	if !jsre.New(pattern, flags).Test(s) {
		return false, nil
	}
	digits := strings.ToUpper(strings.Replace(s, "-", "", 1))
	checksum := 0
	for i := 0; i < len(digits); i++ {
		d := int(digits[i] - '0')
		if digits[i] == 'X' {
			d = 10
		}
		checksum += d * (8 - i)
	}
	return checksum%11 == 0, nil
}
