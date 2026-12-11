package main

import (
	"encoding/json"

	"validator/lib_isabarouting"
)

func init() {
	fns["lib-isAbaRouting.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isabarouting.IsAbaRouting(arg(a, 0))
	}
}
