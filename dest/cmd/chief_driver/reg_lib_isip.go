package main

import (
	"encoding/json"

	"validator/lib_isip"
)

func init() {
	fns["lib-isIP.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isip.IsIP(first(a), rest(a)...)
	}
}
