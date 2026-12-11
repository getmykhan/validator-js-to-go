package main

import (
	"encoding/json"

	"validator/lib_isuppercase"
)

func init() {
	fns["lib-isUppercase.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isuppercase.IsUppercase(arg(a, 0))
	}
}
