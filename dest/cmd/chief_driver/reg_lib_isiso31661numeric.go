package main

import (
	"encoding/json"

	"validator/lib_isiso31661numeric"
)

func init() {
	fns["lib-isISO31661Numeric.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isiso31661numeric.IsISO31661Numeric(arg(a, 0))
	}
}
