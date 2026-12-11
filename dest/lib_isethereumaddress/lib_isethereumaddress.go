package lib_isethereumaddress

import (
	"validator/jsre"
	"validator/lib_util_assertString"
)

var re = jsre.New(`^(0x)[0-9a-f]{40}$`, "i")

func IsEthereumAddress(str any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	return re.Test(str.(string)), nil
}
