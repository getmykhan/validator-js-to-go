package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"math"
	"reflect"
	"strconv"

	"validator/jserr"
	"validator/jsval"
)

// maxSafe is the largest integer JSON consumers read exactly; beyond it an int travels as {"$int": "..."}.
const maxSafe = 1<<53 - 1

func decode(raw json.RawMessage) any {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var v any
	if err := d.Decode(&v); err != nil {
		panic(err)
	}
	return v
}

// jsValue turns a decoded wire value into the Go shape the ports take:
// nil, bool, float64 (every JSON number, like JS), string, []any, map[string]any (key order lost; see jsObject).
func jsValue(v any) any {
	switch t := v.(type) {
	case json.Number:
		f, _ := t.Float64()
		return f
	case []any:
		out := make([]any, len(t))
		for i, x := range t {
			out[i] = jsValue(x)
		}
		return out
	case map[string]any:
		if len(t) == 1 {
			if s, ok := t["$int"].(string); ok {
				f, _ := strconv.ParseFloat(s, 64)
				return f
			}
			if s, ok := t["$float"].(string); ok {
				switch s {
				case "nan":
					return math.NaN()
				case "inf":
					return math.Inf(1)
				case "-inf":
					return math.Inf(-1)
				}
			}
		}
		out := make(map[string]any, len(t))
		for k, x := range t {
			out[k] = jsValue(x)
		}
		return out
	}
	return v
}

// arg decodes the i-th argument as a JS value; a missing argument is nil (JS undefined is treated as null here).
func arg(a []json.RawMessage, i int) any {
	if i >= len(a) {
		return nil
	}
	return jsValue(decode(a[i]))
}

// first is the first argument (nil when absent) and rest the arguments after it, as passed: len(rest) tells
// how many were given, so a port can tell JS undefined (not passed) from null.
func first(a []json.RawMessage) any { return arg(a, 0) }

func rest(a []json.RawMessage) []any {
	out := []any{}
	for i := 1; i < len(a); i++ {
		out = append(out, arg(a, i))
	}
	return out
}

// argU is arg, but a missing argument is jsval.Undef rather than nil.
func argU(a []json.RawMessage, i int) any {
	if i >= len(a) {
		return jsval.Undef
	}
	return arg(a, i)
}

// restFrom returns the arguments from index i on, as passed.
func restFrom(a []json.RawMessage, i int) []any {
	out := []any{}
	for ; i < len(a); i++ {
		out = append(out, arg(a, i))
	}
	return out
}

// present reports whether the i-th argument was passed at all (JS undefined when it was not).
// arg returns nil for both undefined and null; use present when the source tells them apart (default parameters, `=== undefined`).
func present(a []json.RawMessage, i int) bool { return i < len(a) }

// argStr decodes the i-th argument as a string; anything else raises TypeError, like assertString.
func argStr(a []json.RawMessage, i int) string {
	v := arg(a, i)
	s, ok := v.(string)
	if !ok {
		panic(jserr.TypeError{Msg: "Expected a string"})
	}
	return s
}

func enc(x any) any {
	if x == nil {
		return nil
	}
	if b, ok := x.([]byte); ok {
		return map[string]any{"$bytes": base64.StdEncoding.EncodeToString(b)}
	}
	v := reflect.ValueOf(x)
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return encInt(v.Int() > maxSafe || v.Int() < -maxSafe, strconv.FormatInt(v.Int(), 10), v.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return encInt(v.Uint() > maxSafe, strconv.FormatUint(v.Uint(), 10), v.Uint())
	case reflect.Float32, reflect.Float64:
		f := v.Float()
		switch {
		case math.IsNaN(f):
			return map[string]any{"$float": "nan"}
		case math.IsInf(f, 1):
			return map[string]any{"$float": "inf"}
		case math.IsInf(f, -1):
			return map[string]any{"$float": "-inf"}
		}
		return f
	case reflect.Bool, reflect.String:
		return x
	case reflect.Slice, reflect.Array:
		out := make([]any, v.Len())
		for i := range out {
			out[i] = enc(v.Index(i).Interface())
		}
		return out
	case reflect.Map:
		if v.Type().Key().Kind() != reflect.String {
			panic(unencodable{v.Type().String()})
		}
		out := map[string]any{}
		for _, k := range v.MapKeys() {
			out[k.String()] = enc(v.MapIndex(k).Interface())
		}
		return out
	case reflect.Pointer, reflect.Interface:
		if v.IsNil() {
			return nil
		}
		return enc(v.Elem().Interface())
	}
	panic(unencodable{v.Type().String()})
}

func encInt(big bool, s string, n any) any {
	if big {
		return map[string]any{"$int": s}
	}
	return n
}
