package main

import (
	"encoding/json"

	"validator/lib_isrfc3339"
)

func init() {
	fns["lib-isRFC3339.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isrfc3339.IsRFC3339(arg(a, 0))
	}
}
