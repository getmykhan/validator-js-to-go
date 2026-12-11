package main

import (
	"encoding/json"

	"validator/lib_util_toString"
)

func init() {
	fns["lib-util-toString.default"] = func(a []json.RawMessage) (any, error) {
		return lib_util_toString.ToString(arg(a, 0)), nil
	}
}
