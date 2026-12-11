package main

import (
	"encoding/json"

	"validator/lib_ispostalcode"
)

func init() {
	fns["lib-isPostalCode.default"] = func(a []json.RawMessage) (any, error) {
		return lib_ispostalcode.IsPostalCode(first(a), rest(a)...)
	}
}
