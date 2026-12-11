package main

import (
	"encoding/json"

	"validator/lib_util_checkHost"
)

func init() {
	fns["lib-util-checkHost.default"] = func(a []json.RawMessage) (any, error) {
		return lib_util_checkHost.CheckHost(arg(a, 0), arg(a, 1))
	}
}
