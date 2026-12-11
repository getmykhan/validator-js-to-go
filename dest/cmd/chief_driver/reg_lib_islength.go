package main

import (
	"encoding/json"

	"validator/lib_islength"
)

func init() {
	fns["lib-isLength.default"] = func(a []json.RawMessage) (any, error) {
		return lib_islength.IsLength(first(a), rest(a)...)
	}
}
