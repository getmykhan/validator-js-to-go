package main

import (
	"encoding/json"

	"validator/lib_ismultibyte"
)

func init() {
	fns["lib-isMultibyte.default"] = func(a []json.RawMessage) (any, error) {
		return lib_ismultibyte.IsMultibyte(arg(a, 0))
	}
}
