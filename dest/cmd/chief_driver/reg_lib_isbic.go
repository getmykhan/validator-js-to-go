package main

import (
	"encoding/json"

	"validator/lib_isbic"
)

func init() {
	fns["lib-isBIC.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isbic.IsBIC(arg(a, 0))
	}
}
