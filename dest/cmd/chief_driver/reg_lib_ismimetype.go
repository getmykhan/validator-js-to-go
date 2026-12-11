package main

import (
	"encoding/json"

	"validator/lib_ismimetype"
)

func init() {
	fns["lib-isMimeType.default"] = func(a []json.RawMessage) (any, error) {
		return lib_ismimetype.IsMimeType(arg(a, 0))
	}
}
