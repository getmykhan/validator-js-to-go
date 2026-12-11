package main

import (
	"encoding/json"

	"validator/lib_striplow"
)

func init() {
	fns["lib-stripLow.default"] = func(a []json.RawMessage) (any, error) {
		return lib_striplow.StripLow(first(a), rest(a)...)
	}
}
