package main

import (
	"encoding/json"

	"validator/lib_ismagneturi"
)

func init() {
	fns["lib-isMagnetURI.default"] = func(a []json.RawMessage) (any, error) {
		return lib_ismagneturi.IsMagnetURI(arg(a, 0))
	}
}
