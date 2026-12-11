package lib_isbase58

import (
	"validator/jsre"
	"validator/lib_util_assertString"
)

var re = jsre.New(`^[A-HJ-NP-Za-km-z1-9]*$`, "")

func IsBase58(str any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	return re.Test(str.(string)), nil
}
