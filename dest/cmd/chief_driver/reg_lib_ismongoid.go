package main

import (
	"encoding/json"

	"validator/lib_ismongoid"
)

func init() {
	fns["lib-isMongoId.default"] = func(a []json.RawMessage) (any, error) {
		return lib_ismongoid.IsMongoId(arg(a, 0))
	}
}
