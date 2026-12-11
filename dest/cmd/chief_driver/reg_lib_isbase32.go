package main

import (
	"encoding/json"

	"validator/lib_isbase32"
)

func init() {
	fns["lib-isBase32.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isbase32.IsBase32(first(a), rest(a)...)
	}
}
