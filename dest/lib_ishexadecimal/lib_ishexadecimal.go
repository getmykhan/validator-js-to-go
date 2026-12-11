package lib_ishexadecimal

import (
	"validator/jsre"
	"validator/lib_util_assertString"
)

var re = jsre.New(`^(0x|0h)?[0-9A-F]+$`, "i")

func IsHexadecimal(str any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	return re.Test(str.(string)), nil
}
