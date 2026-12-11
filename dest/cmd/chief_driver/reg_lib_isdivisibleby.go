package main

import (
	"encoding/json"

	"validator/lib_isdivisibleby"
)

func init() {
	fns["lib-isDivisibleBy.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isdivisibleby.IsDivisibleBy(first(a), rest(a)...)
	}
}
