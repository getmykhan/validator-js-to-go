package lib_ishexcolor

import (
	"validator/jsre"
	"validator/lib_util_assertString"
)

var re = jsre.New(`^#?([0-9A-F]{3}|[0-9A-F]{4}|[0-9A-F]{6}|[0-9A-F]{8})$`, "i")

func IsHexColor(str any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	return re.Test(str.(string)), nil
}
