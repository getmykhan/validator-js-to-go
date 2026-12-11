package main

import (
	"encoding/json"

	"validator/lib_isiban"
)

func init() {
	fns["lib-isIBAN.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isiban.IsIBAN(first(a), rest(a)...)
	}
}
