package lib_isisrc

import (
	"validator/jsre"
	"validator/lib_util_assertString"
)

var re = jsre.New(`^[A-Z]{2}[0-9A-Z]{3}\d{2}\d{5}$`, "")

func IsISRC(str any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	return re.Test(str.(string)), nil
}
