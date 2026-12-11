package main

import (
	"encoding/json"

	"validator/lib_util_nullUndefinedCheck"
)

func init() {
	fns["lib-util-nullUndefinedCheck.default"] = func(a []json.RawMessage) (any, error) {
		return lib_util_nullUndefinedCheck.IsNullOrUndefined(arg(a, 0)), nil
	}
}
