package main

import (
	"encoding/json"

	"validator/lib_util_typeOf"
)

func init() {
	fns["lib-util-typeOf.default"] = func(a []json.RawMessage) (any, error) {
		return lib_util_typeOf.TypeOf(arg(a, 0)), nil
	}
}
