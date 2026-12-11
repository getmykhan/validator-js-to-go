package main

import (
	"encoding/json"

	"validator/lib_contains"
)

func init() {
	fns["lib-contains.default"] = func(a []json.RawMessage) (any, error) {
		return lib_contains.Contains(first(a), rest(a)...)
	}
}
