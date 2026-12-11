// Package index ports src/index.js: the validator object that collects every validator and sanitizer.
package index

import (
	"validator/jsval"
	"validator/lib_alpha"
	"validator/lib_blacklist"
	"validator/lib_contains"
	"validator/lib_equals"
	"validator/lib_escape"
	"validator/lib_isabarouting"
	"validator/lib_isafter"
	"validator/lib_isalpha"
	"validator/lib_isalphanumeric"
	"validator/lib_isascii"
	"validator/lib_isbase32"
	"validator/lib_isbase58"
	"validator/lib_isbase64"
	"validator/lib_isbefore"
	"validator/lib_isbic"
	"validator/lib_isboolean"
	"validator/lib_isbtcaddress"
	"validator/lib_isbytelength"
	"validator/lib_iscreditcard"
	"validator/lib_iscurrency"
	"validator/lib_isdatauri"
	"validator/lib_isdate"
	"validator/lib_isdecimal"
	"validator/lib_isdivisibleby"
	"validator/lib_isean"
	"validator/lib_isemail"
	"validator/lib_isempty"
	"validator/lib_isethereumaddress"
	"validator/lib_isfloat"
	"validator/lib_isfqdn"
	"validator/lib_isfullwidth"
	"validator/lib_ishalfwidth"
	"validator/lib_ishash"
	"validator/lib_ishexadecimal"
	"validator/lib_ishexcolor"
	"validator/lib_ishsl"
	"validator/lib_isiban"
	"validator/lib_isidentitycard"
	"validator/lib_isimei"
	"validator/lib_isin"
	"validator/lib_isint"
	"validator/lib_isip"
	"validator/lib_isiprange"
	"validator/lib_isisbn"
	"validator/lib_isisin"
	"validator/lib_isiso15924"
	"validator/lib_isiso31661alpha2"
	"validator/lib_isiso31661alpha3"
	"validator/lib_isiso31661numeric"
	"validator/lib_isiso4217"
	"validator/lib_isiso6346"
	"validator/lib_isiso6391"
	"validator/lib_isiso8601"
	"validator/lib_isisrc"
	"validator/lib_isissn"
	"validator/lib_isjson"
	"validator/lib_isjwt"
	"validator/lib_islatlong"
	"validator/lib_islength"
	"validator/lib_islicenseplate"
	"validator/lib_islocale"
	"validator/lib_islowercase"
	"validator/lib_isluhnnumber"
	"validator/lib_ismacaddress"
	"validator/lib_ismagneturi"
	"validator/lib_ismailtouri"
	"validator/lib_ismd5"
	"validator/lib_ismimetype"
	"validator/lib_ismobilephone"
	"validator/lib_ismongoid"
	"validator/lib_ismultibyte"
	"validator/lib_isnumeric"
	"validator/lib_isoctal"
	"validator/lib_ispassportnumber"
	"validator/lib_isport"
	"validator/lib_ispostalcode"
	"validator/lib_isrfc3339"
	"validator/lib_isrgbcolor"
	"validator/lib_issemver"
	"validator/lib_isslug"
	"validator/lib_isstrongpassword"
	"validator/lib_issurrogatepair"
	"validator/lib_istaxid"
	"validator/lib_istime"
	"validator/lib_isulid"
	"validator/lib_isuppercase"
	"validator/lib_isurl"
	"validator/lib_isuuid"
	"validator/lib_isvariablewidth"
	"validator/lib_isvat"
	"validator/lib_iswhitelisted"
	"validator/lib_ltrim"
	"validator/lib_matches"
	"validator/lib_normalizeemail"
	"validator/lib_rtrim"
	"validator/lib_striplow"
	"validator/lib_toboolean"
	"validator/lib_todate"
	"validator/lib_tofloat"
	"validator/lib_toint"
	"validator/lib_trim"
	"validator/lib_unescape"
	"validator/lib_whitelist"
)

// Version is the library version.
const Version = "13.15.26"

// Validator maps each exported name of the JS default export to its port: a function, or a constant value
// (version string, locale lists).
var Validator = map[string]any{
	"version":               Version,
	"toDate":                lib_todate.ToDate,
	"toFloat":               lib_tofloat.ToFloat,
	"toInt":                 lib_toint.ToInt,
	"toBoolean":             lib_toboolean.ToBoolean,
	"equals":                lib_equals.Equals,
	"contains":              lib_contains.Contains,
	"matches":               lib_matches.Matches,
	"isEmail":               lib_isemail.IsEmail,
	"isURL":                 lib_isurl.IsURL,
	"isMACAddress":          lib_ismacaddress.IsMACAddress,
	"isIP":                  lib_isip.IsIP,
	"isIPRange":             lib_isiprange.IsIPRange,
	"isFQDN":                lib_isfqdn.IsFQDN,
	"isBoolean":             lib_isboolean.IsBoolean,
	"isIBAN":                lib_isiban.IsIBAN,
	"isBIC":                 lib_isbic.IsBIC,
	"isAbaRouting":          lib_isabarouting.IsAbaRouting,
	"isAlpha":               lib_isalpha.IsAlpha,
	"isAlphaLocales":        lib_alpha.AlphaKeys,
	"isAlphanumeric":        lib_isalphanumeric.IsAlphanumeric,
	"isAlphanumericLocales": lib_alpha.AlphanumericKeys,
	"isNumeric":             lib_isnumeric.IsNumeric,
	"isPassportNumber":      lib_ispassportnumber.IsPassportNumber,
	"passportNumberLocales": lib_ispassportnumber.Locales(),
	"isPort":                lib_isport.IsPort,
	"isLowercase":           lib_islowercase.IsLowercase,
	"isUppercase":           lib_isuppercase.IsUppercase,
	"isAscii":               lib_isascii.IsAscii,
	"isFullWidth":           lib_isfullwidth.IsFullWidth,
	"isHalfWidth":           lib_ishalfwidth.IsHalfWidth,
	"isVariableWidth":       lib_isvariablewidth.IsVariableWidth,
	"isMultibyte":           lib_ismultibyte.IsMultibyte,
	"isSemVer":              lib_issemver.IsSemVer,
	"isSurrogatePair":       lib_issurrogatepair.IsSurrogatePair,
	"isInt":                 lib_isint.IsInt,
	"isIMEI":                lib_isimei.IsIMEI,
	"isFloat":               lib_isfloat.IsFloat,
	"isFloatLocales":        lib_alpha.DecimalKeys,
	"isDecimal":             lib_isdecimal.IsDecimal,
	"isHexadecimal":         lib_ishexadecimal.IsHexadecimal,
	"isOctal":               lib_isoctal.IsOctal,
	"isDivisibleBy":         lib_isdivisibleby.IsDivisibleBy,
	"isHexColor":            lib_ishexcolor.IsHexColor,
	"isRgbColor":            lib_isrgbcolor.IsRgbColor,
	"isHSL":                 lib_ishsl.IsHSL,
	"isISRC":                lib_isisrc.IsISRC,
	"isMD5":                 lib_ismd5.IsMD5,
	"isHash":                lib_ishash.IsHash,
	"isJWT":                 lib_isjwt.IsJWT,
	"isJSON":                lib_isjson.IsJSON,
	"isEmpty":               lib_isempty.IsEmpty,
	"isLength":              lib_islength.IsLength,
	"isLocale":              lib_islocale.IsLocale,
	"isByteLength":          lib_isbytelength.IsByteLength,
	"isULID":                lib_isulid.IsULID,
	"isUUID":                lib_isuuid.IsUUID,
	"isMongoId":             lib_ismongoid.IsMongoId,
	"isAfter":               lib_isafter.IsAfter,
	"isBefore":              lib_isbefore.IsBefore,
	"isIn":                  lib_isin.IsIn,
	"isLuhnNumber":          lib_isluhnnumber.IsLuhnNumber,
	"isCreditCard":          lib_iscreditcard.IsCreditCard,
	"isIdentityCard":        lib_isidentitycard.IsIdentityCard,
	"isEAN":                 lib_isean.IsEAN,
	"isISIN":                lib_isisin.IsISIN,
	"isISBN":                lib_isisbn.IsISBN,
	"isISSN":                lib_isissn.IsISSN,
	"isMobilePhone":         lib_ismobilephone.IsMobilePhone,
	"isMobilePhoneLocales":  lib_ismobilephone.Locales(),
	"isPostalCode":          lib_ispostalcode.IsPostalCode,
	"isPostalCodeLocales":   lib_ispostalcode.Locales(),
	"isEthereumAddress":     lib_isethereumaddress.IsEthereumAddress,
	"isCurrency":            lib_iscurrency.IsCurrency,
	"isBtcAddress":          lib_isbtcaddress.IsBtcAddress,
	"isISO6346":             lib_isiso6346.IsISO6346,
	"isFreightContainerID":  lib_isiso6346.IsFreightContainerID,
	"isISO6391":             lib_isiso6391.IsISO6391,
	"isISO8601":             lib_isiso8601.IsISO8601,
	"isISO15924":            lib_isiso15924.IsISO15924,
	"isRFC3339":             lib_isrfc3339.IsRFC3339,
	"isISO31661Alpha2":      lib_isiso31661alpha2.IsISO31661Alpha2,
	"isISO31661Alpha3":      lib_isiso31661alpha3.IsISO31661Alpha3,
	"isISO31661Numeric":     lib_isiso31661numeric.IsISO31661Numeric,
	"isISO4217":             lib_isiso4217.IsISO4217,
	"isBase32":              lib_isbase32.IsBase32,
	"isBase58":              lib_isbase58.IsBase58,
	"isBase64":              lib_isbase64.IsBase64,
	"isDataURI":             lib_isdatauri.IsDataURI,
	"isMagnetURI":           lib_ismagneturi.IsMagnetURI,
	"isMailtoURI":           lib_ismailtouri.IsMailtoURI,
	"isMimeType":            lib_ismimetype.IsMimeType,
	"isLatLong":             lib_islatlong.IsLatLong,
	"ltrim":                 lib_ltrim.Ltrim,
	"rtrim":                 lib_rtrim.Rtrim,
	"trim":                  lib_trim.Trim,
	"escape":                lib_escape.Escape,
	"unescape":              lib_unescape.Unescape,
	"stripLow":              lib_striplow.StripLow,
	"whitelist":             lib_whitelist.Whitelist,
	"blacklist":             lib_blacklist.Blacklist,
	"isWhitelisted":         lib_iswhitelisted.IsWhitelisted,
	"normalizeEmail":        lib_normalizeemail.NormalizeEmail,
	"toString":              jsval.ToString, // the global toString of the JS module scope
	"isSlug":                lib_isslug.IsSlug,
	"isStrongPassword":      lib_isstrongpassword.IsStrongPassword,
	"isTaxID":               lib_istaxid.IsTaxID,
	"isDate":                lib_isdate.IsDate,
	"isTime":                lib_istime.IsTime,
	"isLicensePlate":        lib_islicenseplate.IsLicensePlate,
	"isVAT":                 lib_isvat.IsVAT,
	"ibanLocales":           lib_isiban.Locales(),
}
