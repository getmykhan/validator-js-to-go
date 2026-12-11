package main

import (
	"encoding/json"

	"validator/lib_util_includesArray"
)

func init() {
	fns["lib-util-includesArray.default"] = func(a []json.RawMessage) (any, error) {
		return lib_util_includesArray.Includes(arg(a, 0), arg(a, 1))
	}
}
