package main

import (
	"encoding/json"

	"validator/lib_isiprange"
)

func init() {
	fns["lib-isIPRange.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isiprange.IsIPRange(first(a), rest(a)...)
	}
}
