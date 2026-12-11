package main

import (
	"encoding/json"

	"validator/lib_isoctal"
)

func init() {
	fns["lib-isOctal.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isoctal.IsOctal(arg(a, 0))
	}
}
