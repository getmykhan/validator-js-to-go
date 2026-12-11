package main

import (
	"encoding/json"

	"validator/lib_issemver"
)

func init() {
	fns["lib-isSemVer.default"] = func(a []json.RawMessage) (any, error) {
		return lib_issemver.IsSemVer(arg(a, 0))
	}
}
