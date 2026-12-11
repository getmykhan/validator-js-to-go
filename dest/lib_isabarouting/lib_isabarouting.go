// Package lib_isabarouting ports src/lib/isAbaRouting.js.
package lib_isabarouting

import (
	"validator/jsre"
	"validator/lib_util_assertString"
)

var isRoutingReg = jsre.New(`^(?!(1[3-9])|(20)|(3[3-9])|(4[0-9])|(5[0-9])|(60)|(7[3-9])|(8[1-9])|(9[0-2])|(9[3-9]))[0-9]{9}$`, "")

// IsAbaRouting reports whether str is a valid ABA routing number (format and 3-7-1 checksum).
func IsAbaRouting(str any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	if !isRoutingReg.Test(s) {
		return false, nil
	}
	weights := [3]int{3, 7, 1}
	sum := 0
	for i := 0; i < len(s); i++ {
		sum += int(s[i]-'0') * weights[i%3]
	}
	return sum%10 == 0, nil
}
