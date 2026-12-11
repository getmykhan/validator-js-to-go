package main

import (
	"encoding/json"

	"validator/lib_isean"
)

func init() {
	fns["lib-isEAN.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isean.IsEAN(arg(a, 0))
	}
}
