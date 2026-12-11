package main

import (
	"encoding/json"

	"validator/lib_tofloat"
)

func init() {
	fns["lib-toFloat.default"] = func(a []json.RawMessage) (any, error) {
		return lib_tofloat.ToFloat(arg(a, 0))
	}
}
