package lib_isascii

import (
	"validator/jsre"
	"validator/lib_util_assertString"
)

var re = jsre.New(`^[\x00-\x7F]+$`, "")

func IsAscii(str any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	return re.Test(str.(string)), nil
}
