// Package lib_isbic ports src/lib/isBIC.js.
package lib_isbic

import (
	"validator/jsre"
	"validator/jsval"
	"validator/lib_isiso31661alpha2"
	"validator/lib_util_assertString"
)

var isBICReg = jsre.New(`^[A-Za-z]{6}[A-Za-z0-9]{2}([A-Za-z0-9]{3})?$`, "")

// IsBIC reports whether str is a bank identifier code with a known country code.
func IsBIC(str any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	u := jsre.Units(s)
	if len(u) > 6 {
		u = u[:6]
	}
	var country string
	if len(u) > 4 {
		country = jsval.ToUpper(jsre.FromUnits(u[4:]))
	}
	if !lib_isiso31661alpha2.CountryCodes[country] && country != "XK" {
		return false, nil
	}
	return isBICReg.Test(s), nil
}
