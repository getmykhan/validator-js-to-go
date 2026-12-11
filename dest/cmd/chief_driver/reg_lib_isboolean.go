package main

import (
	"encoding/json"

	"validator/lib_isboolean"
)

func init() {
	fns["lib-isBoolean.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isboolean.IsBoolean(first(a), rest(a)...)
	}
}
