package main

import (
	"encoding/json"

	"validator/lib_ltrim"
)

func init() {
	fns["lib-ltrim.default"] = func(a []json.RawMessage) (any, error) {
		return lib_ltrim.Ltrim(first(a), rest(a)...)
	}
}
