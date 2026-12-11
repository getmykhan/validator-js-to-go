package main

import (
	"encoding/json"

	"validator/lib_ismd5"
)

func init() {
	fns["lib-isMD5.default"] = func(a []json.RawMessage) (any, error) {
		return lib_ismd5.IsMD5(arg(a, 0))
	}
}
