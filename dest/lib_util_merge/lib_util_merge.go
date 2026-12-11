// Package lib_util_merge ports src/lib/util/merge.js.
package lib_util_merge

import "validator/jserr"

// Merge fills keys missing from obj with defaults and returns obj. A nil obj with
// non-empty defaults raises TypeError, as `typeof null[key]` does.
func Merge(obj map[string]any, defaults map[string]any) (map[string]any, error) {
	if obj == nil {
		if len(defaults) > 0 {
			return nil, jserr.TypeError{Msg: "Cannot read properties of null"}
		}
		return nil, nil
	}
	for k, v := range defaults {
		if _, ok := obj[k]; !ok {
			obj[k] = v
		}
	}
	return obj, nil
}
