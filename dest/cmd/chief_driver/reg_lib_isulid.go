package main

import (
	"encoding/json"

	"validator/lib_isulid"
)

func init() {
	fns["lib-isULID.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isulid.IsULID(arg(a, 0))
	}
}
