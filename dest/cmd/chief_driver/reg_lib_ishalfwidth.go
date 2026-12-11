package main

import (
	"encoding/json"

	"validator/lib_ishalfwidth"
)

func init() {
	fns["lib-isHalfWidth.default"] = func(a []json.RawMessage) (any, error) {
		return lib_ishalfwidth.IsHalfWidth(arg(a, 0))
	}
}
