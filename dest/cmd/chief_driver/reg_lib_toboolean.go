package main

import (
	"encoding/json"

	"validator/lib_toboolean"
)

func init() {
	fns["lib-toBoolean.default"] = func(a []json.RawMessage) (any, error) {
		return lib_toboolean.ToBoolean(first(a), rest(a)...)
	}
}
