package main

import (
	"encoding/json"

	"validator/lib_isascii"
)

func init() {
	fns["lib-isAscii.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isascii.IsAscii(arg(a, 0))
	}
}
