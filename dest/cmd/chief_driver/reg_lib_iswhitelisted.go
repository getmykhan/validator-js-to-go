package main

import (
	"encoding/json"

	"validator/lib_iswhitelisted"
)

func init() {
	fns["lib-isWhitelisted.default"] = func(a []json.RawMessage) (any, error) {
		return lib_iswhitelisted.IsWhitelisted(arg(a, 0), arg(a, 1))
	}
}
