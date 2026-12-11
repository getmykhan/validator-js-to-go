// Package lib_util_merge ports src/lib/util/merge.js.
package lib_util_merge

// Merge fills keys missing from obj with defaults and returns obj. A nil obj (null or any non-object
// in JS) is replaced with an empty object first.
func Merge(obj map[string]any, defaults map[string]any) (map[string]any, error) {
	if obj == nil {
		obj = map[string]any{}
	}
	for k, v := range defaults {
		if _, ok := obj[k]; !ok {
			obj[k] = v
		}
	}
	return obj, nil
}
