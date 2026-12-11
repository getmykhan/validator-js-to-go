// Package jsopt reads JS options objects the way the validator.js ports need them.
// An options value is one of: nil (null), bool, float64, string, []any, map[string]any;
// "not passed" (JS undefined) is an argument missing from the variadic tail.
package jsopt

import "validator/jserr"

// Arg returns the i-th optional argument and whether it was passed.
func Arg(opts []any, i int) (any, bool) {
	if i < len(opts) {
		return opts[i], true
	}
	return nil, false
}

// Merge is `options = merge(options, defaults)`: undefined gives a copy of defaults, null raises
// TypeError (null[key]), a map keeps its keys and gains missing defaults; a primitive raises TypeError
// (assigning to a property of a primitive in strict mode) when a default is missing.
func Merge(opts []any, i int, defaults map[string]any) (map[string]any, error) {
	v, ok := Arg(opts, i)
	out := map[string]any{}
	if !ok {
		for k, d := range defaults {
			out[k] = d
		}
		return out, nil
	}
	if v == nil {
		if len(defaults) > 0 {
			return nil, jserr.TypeError{Msg: "Cannot read properties of null"}
		}
		return nil, nil
	}
	m, isMap := v.(map[string]any)
	if !isMap {
		if len(defaults) > 0 {
			return nil, jserr.TypeError{Msg: "Cannot create property on primitive"}
		}
		return map[string]any{}, nil
	}
	for k, x := range m {
		out[k] = x
	}
	for k, d := range defaults {
		if _, has := out[k]; !has {
			out[k] = d
		}
	}
	return out, nil
}

// Truthy is JS truthiness of a value.
func Truthy(v any) bool {
	switch t := v.(type) {
	case nil:
		return false
	case bool:
		return t
	case float64:
		return t != 0 && t == t
	case string:
		return t != ""
	}
	return true
}

// Str reads m[key] as a string, reporting whether it is one.
func Str(m map[string]any, key string) (string, bool) {
	s, ok := m[key].(string)
	return s, ok
}

// Num reads m[key] as a number, reporting whether it is one.
func Num(m map[string]any, key string) (float64, bool) {
	f, ok := m[key].(float64)
	return f, ok
}
