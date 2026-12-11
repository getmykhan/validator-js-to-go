package main

import (
	"encoding/json"

	"validator/lib_isbefore"
)

func init() {
	fns["lib-isBefore.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isbefore.IsBefore(first(a), rest(a)...)
	}
}
