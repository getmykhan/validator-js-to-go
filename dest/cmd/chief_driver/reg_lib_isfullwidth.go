package main

import (
	"encoding/json"

	"validator/lib_isfullwidth"
)

func init() {
	fns["lib-isFullWidth.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isfullwidth.IsFullWidth(arg(a, 0))
	}
}
