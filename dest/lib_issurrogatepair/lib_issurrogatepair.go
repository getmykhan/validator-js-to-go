package lib_issurrogatepair

import (
	"validator/jsre"
	"validator/lib_util_assertString"
)

var re = jsre.New(`[\uD800-\uDBFF][\uDC00-\uDFFF]`, "")

func IsSurrogatePair(str any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	return re.Test(str.(string)), nil
}
