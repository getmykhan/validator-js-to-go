package main

import (
	"encoding/json"

	"validator/lib_rtrim"
)

func init() {
	fns["lib-rtrim.default"] = func(a []json.RawMessage) (any, error) {
		return lib_rtrim.Rtrim(first(a), rest(a)...)
	}
}
