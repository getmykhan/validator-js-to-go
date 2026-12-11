package main

import (
	"encoding/json"

	"validator/lib_isissn"
)

func init() {
	fns["lib-isISSN.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isissn.IsISSN(first(a), rest(a)...)
	}
}
