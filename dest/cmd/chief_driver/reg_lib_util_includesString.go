package main

import (
	"encoding/json"

	"validator/lib_util_includesString"
)

func init() {
	fns["lib-util-includesString.default"] = func(a []json.RawMessage) (any, error) {
		return lib_util_includesString.Includes(arg(a, 0), arg(a, 1))
	}
}
