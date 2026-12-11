package main

import (
	"encoding/json"

	"validator/lib_trim"
)

func init() {
	fns["lib-trim.default"] = func(a []json.RawMessage) (any, error) {
		return lib_trim.Trim(first(a), rest(a)...)
	}
}
