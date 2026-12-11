package main

import (
	"encoding/json"

	"validator/lib_issurrogatepair"
)

func init() {
	fns["lib-isSurrogatePair.default"] = func(a []json.RawMessage) (any, error) {
		return lib_issurrogatepair.IsSurrogatePair(arg(a, 0))
	}
}
