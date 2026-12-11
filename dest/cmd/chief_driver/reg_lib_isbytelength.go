package main

import (
	"encoding/json"

	"validator/lib_isbytelength"
)

func init() {
	fns["lib-isByteLength.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isbytelength.IsByteLength(first(a), rest(a)...)
	}
}
