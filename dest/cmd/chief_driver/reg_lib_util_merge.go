package main

import (
	"encoding/json"

	"validator/lib_util_merge"
)

func init() {
	fns["lib-util-merge.default"] = func(a []json.RawMessage) (any, error) {
		obj, _ := arg(a, 0).(map[string]any)
		def, _ := arg(a, 1).(map[string]any)
		r, err := lib_util_merge.Merge(obj, def)
		if r == nil {
			return nil, err
		}
		return r, err
	}
}
