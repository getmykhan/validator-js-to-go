package main

import (
	"encoding/json"

	"validator/lib_isempty"
)

func init() {
	fns["lib-isEmpty.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isempty.IsEmpty(first(a), rest(a)...)
	}
}
