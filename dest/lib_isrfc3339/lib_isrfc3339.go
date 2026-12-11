package lib_isrfc3339

import (
	"validator/jsre"
	"validator/lib_util_assertString"
)

var re = jsre.New(`^[0-9]{4}-(0[1-9]|1[0-2])-([12]\d|0[1-9]|3[01])[ tT]([01][0-9]|2[0-3]):[0-5][0-9]:([0-5][0-9]|60)(\.[0-9]+)?([zZ]|[-+]([01][0-9]|2[0-3]):[0-5][0-9])$`, "")

func IsRFC3339(str any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	return re.Test(str.(string)), nil
}
