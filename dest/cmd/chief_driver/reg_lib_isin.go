package main

import (
	"encoding/json"

	"validator/lib_isin"
)

func init() {
	fns["lib-isIn.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isin.IsIn(first(a), rest(a)...)
	}
}
