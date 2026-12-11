package lib_isulid

import (
	"validator/jsre"
	"validator/lib_util_assertString"
)

var re = jsre.New(`^[0-7][0-9A-HJKMNP-TV-Z]{25}$`, "i")

func IsULID(str any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	return re.Test(str.(string)), nil
}
