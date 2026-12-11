package main

import (
	"encoding/json"

	"validator/lib_isafter"
)

func init() {
	fns["lib-isAfter.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isafter.IsAfter(first(a), rest(a)...)
	}
}
