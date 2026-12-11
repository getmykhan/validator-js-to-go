package main

import (
	"encoding/json"

	"validator/lib_isiso6346"
)

func init() {
	fns["lib-isISO6346.isISO6346"] = func(a []json.RawMessage) (any, error) {
		return lib_isiso6346.IsISO6346(arg(a, 0))
	}
	fns["lib-isISO6346.isFreightContainerID"] = func(a []json.RawMessage) (any, error) {
		return lib_isiso6346.IsFreightContainerID(arg(a, 0))
	}
}
