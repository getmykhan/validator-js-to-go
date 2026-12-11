package main

import (
	"encoding/json"

	"validator/lib_matches"
)

func init() {
	fns["lib-matches.default"] = func(a []json.RawMessage) (any, error) {
		return lib_matches.Matches(first(a), argU(a, 1), restFrom(a, 2)...)
	}
}
