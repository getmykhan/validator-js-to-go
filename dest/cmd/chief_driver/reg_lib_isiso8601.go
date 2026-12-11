package main

import (
	"encoding/json"

	"validator/lib_isiso8601"
)

func init() {
	fns["lib-isISO8601.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isiso8601.IsISO8601(first(a), rest(a)...)
	}
}
