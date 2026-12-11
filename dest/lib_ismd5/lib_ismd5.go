package lib_ismd5

import (
	"validator/jsre"
	"validator/lib_util_assertString"
)

var re = jsre.New(`^[a-f0-9]{32}$`, "")

func IsMD5(str any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	return re.Test(str.(string)), nil
}
