package main

import (
	"encoding/json"

	"validator/lib_isfloat"
)

func init() {
	fns["lib-isFloat.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isfloat.IsFloat(first(a), rest(a)...)
	}
}
