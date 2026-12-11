package main

import (
	"encoding/json"

	"validator/lib_isalpha"
)

func init() {
	fns["lib-isAlpha.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isalpha.IsAlpha(first(a), rest(a)...)
	}
}
