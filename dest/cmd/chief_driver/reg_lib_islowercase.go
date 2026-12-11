package main

import (
	"encoding/json"

	"validator/lib_islowercase"
)

func init() {
	fns["lib-isLowercase.default"] = func(a []json.RawMessage) (any, error) {
		return lib_islowercase.IsLowercase(arg(a, 0))
	}
}
