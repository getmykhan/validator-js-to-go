// dump_alpha prints every table of the lib_alpha port as JSON, in the shape .chief/tools/dump_alpha.mjs prints for the JS source.
package main

import (
	"encoding/json"
	"os"

	"validator/jsre"
	"validator/lib_alpha"
)

func patterns(m map[string]*jsre.Re) map[string][2]string {
	out := map[string][2]string{}
	for k, r := range m {
		out[k] = [2]string{r.Source, r.Flags}
	}
	return out
}

func main() {
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	enc.Encode(map[string]any{
		"alpha":            patterns(lib_alpha.Alpha),
		"alphanumeric":     patterns(lib_alpha.Alphanumeric),
		"decimal":          lib_alpha.Decimal,
		"alphaKeys":        lib_alpha.AlphaKeys,
		"alphanumericKeys": lib_alpha.AlphanumericKeys,
		"decimalKeys":      lib_alpha.DecimalKeys,
		"englishLocales":   lib_alpha.EnglishLocales,
		"arabicLocales":    lib_alpha.ArabicLocales,
		"farsiLocales":     lib_alpha.FarsiLocales,
		"bengaliLocales":   lib_alpha.BengaliLocales,
		"dotDecimal":       lib_alpha.DotDecimal,
		"commaDecimal":     lib_alpha.CommaDecimal,
	})
}
