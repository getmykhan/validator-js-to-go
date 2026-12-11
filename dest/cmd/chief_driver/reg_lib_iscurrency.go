package main

import (
	"encoding/json"

	"validator/lib_iscurrency"
)

func init() {
	fns["lib-isCurrency.default"] = func(a []json.RawMessage) (any, error) {
		return lib_iscurrency.IsCurrency(first(a), rest(a)...)
	}
}
