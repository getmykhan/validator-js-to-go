// Package lib_isimei ports src/lib/isIMEI.js.
package lib_isimei

import (
	"strings"

	"validator/jsopt"
	"validator/jsre"
	"validator/lib_util_assertString"
)

var withoutHyphens = jsre.New(`^[0-9]{15}$`, "")
var withHyphens = jsre.New(`^\d{2}-\d{6}-\d{6}-\d{1}$`, "")

// IsIMEI ports isIMEI(str, options) with allow_hyphens; the last digit is a Luhn check digit.
func IsIMEI(str any, opts ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	re := withoutHyphens
	if o := jsopt.Get(opts, 0); jsopt.Truthy(o) && jsopt.Truthy(jsopt.Prop(o, "allow_hyphens")) {
		re = withHyphens
	}
	if !re.Test(s) {
		return false, nil
	}
	s = strings.ReplaceAll(s, "-", "")
	sum, mul := 0, 2
	for i := 0; i < 14; i++ {
		tp := int(s[13-i]-'0') * mul
		if tp >= 10 {
			sum += tp%10 + 1
		} else {
			sum += tp
		}
		if mul == 1 {
			mul++
		} else {
			mul--
		}
	}
	return (10-sum%10)%10 == int(s[14]-'0'), nil
}
