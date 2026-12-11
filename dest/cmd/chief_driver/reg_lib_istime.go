package main

import (
	"encoding/json"

	"validator/lib_istime"
)

func init() {
	fns["lib-isTime.default"] = func(a []json.RawMessage) (any, error) {
		return lib_istime.IsTime(first(a), rest(a)...)
	}
}
