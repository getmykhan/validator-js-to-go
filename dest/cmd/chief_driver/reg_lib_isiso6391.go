package main

import (
	"encoding/json"

	"validator/lib_isiso6391"
)

func init() {
	fns["lib-isISO6391.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isiso6391.IsISO6391(arg(a, 0))
	}
}
