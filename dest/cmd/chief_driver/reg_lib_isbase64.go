package main

import (
	"encoding/json"

	"validator/lib_isbase64"
)

func init() {
	fns["lib-isBase64.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isbase64.IsBase64(first(a), rest(a)...)
	}
}
