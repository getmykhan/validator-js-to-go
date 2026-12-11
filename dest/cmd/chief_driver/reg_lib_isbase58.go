package main

import (
	"encoding/json"

	"validator/lib_isbase58"
)

func init() {
	fns["lib-isBase58.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isbase58.IsBase58(arg(a, 0))
	}
}
