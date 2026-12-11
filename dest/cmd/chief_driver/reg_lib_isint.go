package main

import (
	"encoding/json"

	"validator/lib_isint"
)

func init() {
	fns["lib-isInt.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isint.IsInt(first(a), rest(a)...)
	}
}
