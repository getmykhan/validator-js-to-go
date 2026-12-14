package main

import (
	"encoding/json"

	"validator/lib_util_algorithms"
)

func init() {
	fns["lib-util-algorithms.iso7064Check"] = func(a []json.RawMessage) (any, error) {
		return lib_util_algorithms.Iso7064Check(argStr(a, 0)), nil
	}
	fns["lib-util-algorithms.luhnCheck"] = func(a []json.RawMessage) (any, error) {
		return lib_util_algorithms.LuhnCheck(argStr(a, 0)), nil
	}
	fns["lib-util-algorithms.verhoeffCheck"] = func(a []json.RawMessage) (any, error) {
		return lib_util_algorithms.VerhoeffCheckStrict(argStr(a, 0))
	}
	fns["lib-util-algorithms.reverseMultiplyAndSum"] = func(a []json.RawMessage) (any, error) {
		var ds []float64
		for _, d := range arg(a, 0).([]any) {
			ds = append(ds, d.(float64))
		}
		return lib_util_algorithms.ReverseMultiplyAndSum(ds, arg(a, 1).(float64)), nil
	}
}
