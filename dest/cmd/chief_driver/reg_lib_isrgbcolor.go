package main

import (
	"encoding/json"

	"validator/lib_isrgbcolor"
)

func init() {
	fns["lib-isRgbColor.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isrgbcolor.IsRgbColor(first(a), rest(a)...)
	}
}
