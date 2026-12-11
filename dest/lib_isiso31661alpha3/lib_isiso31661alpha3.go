package lib_isiso31661alpha3

import (
	"validator/jserr"
	"validator/jsopt"
	"validator/jsval"
	"validator/lib_util_assertString"
)

var codes = map[string]bool{"ABW": true, "AFG": true, "AGO": true, "AIA": true, "ALA": true, "ALB": true, "AND": true, "ARE": true, "ARG": true, "ARM": true, "ASM": true, "ATA": true, "ATF": true, "ATG": true, "AUS": true, "AUT": true, "AZE": true, "BDI": true, "BEL": true, "BEN": true, "BES": true, "BFA": true, "BGD": true, "BGR": true, "BHR": true, "BHS": true, "BIH": true, "BLM": true, "BLR": true, "BLZ": true, "BMU": true, "BOL": true, "BRA": true, "BRB": true, "BRN": true, "BTN": true, "BVT": true, "BWA": true, "CAF": true, "CAN": true, "CCK": true, "CHE": true, "CHL": true, "CHN": true, "CIV": true, "CMR": true, "COD": true, "COG": true, "COK": true, "COL": true, "COM": true, "CPV": true, "CRI": true, "CUB": true, "CUW": true, "CXR": true, "CYM": true, "CYP": true, "CZE": true, "DEU": true, "DJI": true, "DMA": true, "DNK": true, "DOM": true, "DZA": true, "ECU": true, "EGY": true, "ERI": true, "ESH": true, "ESP": true, "EST": true, "ETH": true, "FIN": true, "FJI": true, "FLK": true, "FRA": true, "FRO": true, "FSM": true, "GAB": true, "GBR": true, "GEO": true, "GGY": true, "GHA": true, "GIB": true, "GIN": true, "GLP": true, "GMB": true, "GNB": true, "GNQ": true, "GRC": true, "GRD": true, "GRL": true, "GTM": true, "GUF": true, "GUM": true, "GUY": true, "HKG": true, "HMD": true, "HND": true, "HRV": true, "HTI": true, "HUN": true, "IDN": true, "IMN": true, "IND": true, "IOT": true, "IRL": true, "IRN": true, "IRQ": true, "ISL": true, "ISR": true, "ITA": true, "JAM": true, "JEY": true, "JOR": true, "JPN": true, "KAZ": true, "KEN": true, "KGZ": true, "KHM": true, "KIR": true, "KNA": true, "KOR": true, "KWT": true, "LAO": true, "LBN": true, "LBR": true, "LBY": true, "LCA": true, "LIE": true, "LKA": true, "LSO": true, "LTU": true, "LUX": true, "LVA": true, "MAC": true, "MAF": true, "MAR": true, "MCO": true, "MDA": true, "MDG": true, "MDV": true, "MEX": true, "MHL": true, "MKD": true, "MLI": true, "MLT": true, "MMR": true, "MNE": true, "MNG": true, "MNP": true, "MOZ": true, "MRT": true, "MSR": true, "MTQ": true, "MUS": true, "MWI": true, "MYS": true, "MYT": true, "NAM": true, "NCL": true, "NER": true, "NFK": true, "NGA": true, "NIC": true, "NIU": true, "NLD": true, "NOR": true, "NPL": true, "NRU": true, "NZL": true, "OMN": true, "PAK": true, "PAN": true, "PCN": true, "PER": true, "PHL": true, "PLW": true, "PNG": true, "POL": true, "PRI": true, "PRK": true, "PRT": true, "PRY": true, "PSE": true, "PYF": true, "QAT": true, "REU": true, "ROU": true, "RUS": true, "RWA": true, "SAU": true, "SDN": true, "SEN": true, "SGP": true, "SGS": true, "SHN": true, "SJM": true, "SLB": true, "SLE": true, "SLV": true, "SMR": true, "SOM": true, "SPM": true, "SRB": true, "SSD": true, "STP": true, "SUR": true, "SVK": true, "SVN": true, "SWE": true, "SWZ": true, "SXM": true, "SYC": true, "SYR": true, "TCA": true, "TCD": true, "TGO": true, "THA": true, "TJK": true, "TKL": true, "TKM": true, "TLS": true, "TON": true, "TTO": true, "TUN": true, "TUR": true, "TUV": true, "TWN": true, "TZA": true, "UGA": true, "UKR": true, "UMI": true, "URY": true, "USA": true, "UZB": true, "VAT": true, "VCT": true, "VEN": true, "VGB": true, "VIR": true, "VNM": true, "VUT": true, "WLF": true, "WSM": true, "YEM": true, "ZAF": true, "ZMB": true, "ZWE": true}

// userAssigned ports the userAssignedCodes reduce: elements that test as 3 ASCII letters are upper-cased
// (a matching non-string raises TypeError on toUpperCase); a truthy non-array raises TypeError on reduce.
func userAssigned(v any) ([]string, error) {
	if !jsopt.Truthy(v) {
		return nil, nil
	}
	arr, ok := v.([]any)
	if !ok {
		return nil, jserr.TypeError{Msg: "(intermediate value).reduce is not a function"}
	}
	var out []string
	for _, el := range arr {
		t := jsval.ToString(el)
		if len(t) != 3 {
			continue
		}
		match := true
		for i := 0; i < len(t); i++ {
			if c := t[i] | 0x20; c < 'a' || c > 'z' {
				match = false
			}
		}
		if !match {
			continue
		}
		s, isStr := el.(string)
		if !isStr {
			return nil, jserr.TypeError{Msg: "userAssignedCode.toUpperCase is not a function"}
		}
		out = append(out, jsval.ToUpper(s))
	}
	return out, nil
}

// IsISO31661Alpha3 ports isISO31661Alpha3(str, options = {}).
func IsISO31661Alpha3(str any, opts ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(str); err != nil {
		return false, err
	}
	o := jsopt.Get(opts, 0)
	if o == nil {
		return false, jserr.TypeError{Msg: "Cannot destructure property 'userAssignedCodes' of 'options' as it is null."}
	}
	var list any = jsval.Undef
	if o != jsval.Undef {
		list = jsopt.Prop(o, "userAssignedCodes")
	}
	extra, err := userAssigned(list)
	if err != nil {
		return false, err
	}
	s := jsval.ToUpper(str.(string))
	for _, c := range extra {
		if c == s {
			return true, nil
		}
	}
	return codes[s], nil
}
