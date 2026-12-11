package main

import (
	"encoding/json"

	"validator/lib_isbtcaddress"
)

func init() {
	fns["lib-isBtcAddress.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isbtcaddress.IsBtcAddress(arg(a, 0))
	}
}
