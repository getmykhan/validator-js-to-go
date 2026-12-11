package lib_isoctal

import (
	"validator/jsre"
	"validator/lib_util_assertString"
)

var re = jsre.New(`^(0o)?[0-7]+$`, "i")

func IsOctal(str any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	return re.Test(str.(string)), nil
}
