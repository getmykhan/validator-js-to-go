package main

import (
	"encoding/json"

	"validator/lib_isethereumaddress"
)

func init() {
	fns["lib-isEthereumAddress.default"] = func(a []json.RawMessage) (any, error) {
		return lib_isethereumaddress.IsEthereumAddress(arg(a, 0))
	}
}
