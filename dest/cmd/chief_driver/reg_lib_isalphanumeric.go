package main

import (
	"encoding/json"

	"validator/lib_isalphanumeric"
)

func init() {
	fns["lib-isAlphanumeric.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isalphanumeric.IsAlphanumeric(first(a), rest(a)...)
	}
}
