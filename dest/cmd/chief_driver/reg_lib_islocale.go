package main

import (
	"encoding/json"

	"validator/lib_islocale"
)

func init() {
	fns["lib-isLocale.default"] = func(a []json.RawMessage) (any, error) {
		return lib_islocale.IsLocale(arg(a, 0))
	}
}
