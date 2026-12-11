package lib_isfullwidth

import (
	"validator/jsre"
	"validator/lib_util_assertString"
)

var re = jsre.New(`[^ -~｡-ﾟﾠ-ￜ￨-￮0-9a-zA-Z]`, "")

// FullWidth is the exported pattern.
var FullWidth = re

func IsFullWidth(str any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	return re.Test(str.(string)), nil
}
