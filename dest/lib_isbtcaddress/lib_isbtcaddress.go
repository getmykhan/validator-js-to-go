package lib_isbtcaddress

import (
	"validator/jsre"
	"validator/lib_util_assertString"
)

var bech32 = jsre.New(`^(bc1|tb1|bc1p|tb1p)[ac-hj-np-z02-9]{39,58}$`, "")
var base58 = jsre.New(`^(1|2|3|m)[A-HJ-NP-Za-km-z1-9]{25,39}$`, "")

func IsBtcAddress(str any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	return bech32.Test(s) || base58.Test(s), nil
}
