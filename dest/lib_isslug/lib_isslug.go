package lib_isslug

import (
	"validator/jsre"
	"validator/lib_util_assertString"
)

var re = jsre.New(`^[^\s-_](?!.*?[-_]{2,})[a-z0-9-\\][^\s]*[^-_\s]$`, "")

func IsSlug(str any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	return re.Test(str.(string)), nil
}
