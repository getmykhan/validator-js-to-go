package main

import (
	"encoding/json"

	"validator/lib_isslug"
)

func init() {
	fns["lib-isSlug.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isslug.IsSlug(arg(a, 0))
	}
}
