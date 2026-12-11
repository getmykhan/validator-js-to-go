// Package lib_toboolean ports src/lib/toBoolean.js.
package lib_toboolean

import (
	"validator/jsopt"
	"validator/jsre"
	"validator/lib_util_assertString"
)

var isTrue = jsre.New(`^true$`, "i")
var isFalse = jsre.New(`^false$`, "i")

// ToBoolean: in strict mode only "1" and "true" are true; otherwise everything but "0", "false" and "" is.
func ToBoolean(str any, strict ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	if len(strict) > 0 && jsopt.Truthy(strict[0]) {
		return s == "1" || isTrue.Test(s), nil
	}
	return s != "0" && !isFalse.Test(s) && s != "", nil
}
