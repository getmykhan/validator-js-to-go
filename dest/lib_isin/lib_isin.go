// Package lib_isin ports src/lib/isIn.js.
package lib_isin

import (
	"strings"

	"validator/jserr"
	"validator/jsopt"
	"validator/lib_util_assertString"
	"validator/lib_util_toString"
)

// IsIn ports isIn(str, options): options is an array (entries stringified), an object (own keys) or a string to search.
func IsIn(str any, opts ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	s := str.(string)
	switch o := jsopt.Get(opts, 0).(type) {
	case []any:
		for _, x := range o {
			if lib_util_toString.ToString(x) == s {
				return true, nil
			}
		}
	case map[string]any:
		_, has := o[s]
		return has, nil
	case nil:
		if len(opts) > 0 { // typeof null === 'object', so null.hasOwnProperty throws
			return false, jserr.TypeError{Msg: "Cannot read properties of null (reading 'hasOwnProperty')"}
		}
	case string:
		return o != "" && strings.Contains(o, s), nil
	}
	return false, nil
}
