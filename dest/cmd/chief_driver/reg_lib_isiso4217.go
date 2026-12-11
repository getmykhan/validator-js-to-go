package main

import (
	"encoding/json"

	"validator/lib_isiso4217"
)

func init() {
	fns["lib-isISO4217.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isiso4217.IsISO4217(arg(a, 0))
	}
}
