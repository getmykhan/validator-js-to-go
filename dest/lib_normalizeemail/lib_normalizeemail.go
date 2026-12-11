package lib_normalizeemail

import (
	"regexp"
	"strings"

	"validator/jserr"
	"validator/jsopt"
	"validator/jsre"
	"validator/jsval"
)

var defaults = map[string]any{
	"all_lowercase":                   true,
	"gmail_lowercase":                 true,
	"gmail_remove_dots":               true,
	"gmail_remove_subaddress":         true,
	"gmail_convert_googlemaildotcom":  true,
	"outlookdotcom_lowercase":         true,
	"outlookdotcom_remove_subaddress": true,
	"yahoo_lowercase":                 true,
	"yahoo_remove_subaddress":         true,
	"yandex_lowercase":                true,
	"yandex_convert_yandexru":         true,
	"icloud_lowercase":                true,
	"icloud_remove_subaddress":        true,
}

var icloudDomains = []string{"icloud.com", "me.com"}
var outlookdotcomDomains = []string{"hotmail.at", "hotmail.be", "hotmail.ca", "hotmail.cl", "hotmail.co.il", "hotmail.co.nz", "hotmail.co.th", "hotmail.co.uk", "hotmail.com", "hotmail.com.ar", "hotmail.com.au", "hotmail.com.br", "hotmail.com.gr", "hotmail.com.mx", "hotmail.com.pe", "hotmail.com.tr", "hotmail.com.vn", "hotmail.cz", "hotmail.de", "hotmail.dk", "hotmail.es", "hotmail.fr", "hotmail.hu", "hotmail.id", "hotmail.ie", "hotmail.in", "hotmail.it", "hotmail.jp", "hotmail.kr", "hotmail.lv", "hotmail.my", "hotmail.ph", "hotmail.pt", "hotmail.sa", "hotmail.sg", "hotmail.sk", "live.be", "live.co.uk", "live.com", "live.com.ar", "live.com.mx", "live.de", "live.es", "live.eu", "live.fr", "live.it", "live.nl", "msn.com", "outlook.at", "outlook.be", "outlook.cl", "outlook.co.il", "outlook.co.nz", "outlook.co.th", "outlook.com", "outlook.com.ar", "outlook.com.au", "outlook.com.br", "outlook.com.gr", "outlook.com.pe", "outlook.com.tr", "outlook.com.vn", "outlook.cz", "outlook.de", "outlook.dk", "outlook.es", "outlook.fr", "outlook.hu", "outlook.id", "outlook.ie", "outlook.in", "outlook.it", "outlook.jp", "outlook.kr", "outlook.lv", "outlook.my", "outlook.ph", "outlook.pt", "outlook.sa", "outlook.sg", "outlook.sk", "passport.com"}
var yahooDomains = []string{"rocketmail.com", "yahoo.ca", "yahoo.co.uk", "yahoo.com", "yahoo.de", "yahoo.fr", "yahoo.in", "yahoo.it", "ymail.com"}
var yandexDomains = []string{"yandex.ru", "yandex.ua", "yandex.kz", "yandex.com", "yandex.by", "ya.ru"}

func in(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

var dots = jsre.New(`\.+`, "")

var _ = regexp.MustCompile

// dotsReplacer drops single dots but keeps runs of consecutive dots.
func dotsReplacer(g []string) string {
	if len(g[0]) > 1 {
		return g[0]
	}
	return ""
}

func isStr(email any) (string, error) {
	s, ok := email.(string)
	if !ok {
		return "", jserr.TypeError{Msg: "email.split is not a function"}
	}
	return s, nil
}

// NormalizeEmail ports normalizeEmail(email, options) with merge(options, defaults); it answers false (JS false)
// when the local part is empty after the provider specific clean-up.
func NormalizeEmail(email any, opts ...any) (any, error) {
	o, err := jsopt.Merge(opts, 0, defaults)
	if err != nil {
		return nil, err
	}
	s, err := isStr(email)
	if err != nil {
		return nil, err
	}
	raw := strings.Split(s, "@")
	domain := raw[len(raw)-1]
	user := strings.Join(raw[:len(raw)-1], "@")
	domain = jsval.ToLower(domain)
	t := func(key string) bool { return jsopt.Truthy(o[key]) }
	switch {
	case domain == "gmail.com" || domain == "googlemail.com":
		if t("gmail_remove_subaddress") {
			user = strings.Split(user, "+")[0]
		}
		if t("gmail_remove_dots") {
			user = dots.ReplaceFunc(user, dotsReplacer)
		}
		if user == "" {
			return false, nil
		}
		if t("all_lowercase") || t("gmail_lowercase") {
			user = jsval.ToLower(user)
		}
		if t("gmail_convert_googlemaildotcom") {
			domain = "gmail.com"
		}
	case in(icloudDomains, domain):
		if t("icloud_remove_subaddress") {
			user = strings.Split(user, "+")[0]
		}
		if user == "" {
			return false, nil
		}
		if t("all_lowercase") || t("icloud_lowercase") {
			user = jsval.ToLower(user)
		}
	case in(outlookdotcomDomains, domain):
		if t("outlookdotcom_remove_subaddress") {
			user = strings.Split(user, "+")[0]
		}
		if user == "" {
			return false, nil
		}
		if t("all_lowercase") || t("outlookdotcom_lowercase") {
			user = jsval.ToLower(user)
		}
	case in(yahooDomains, domain):
		if t("yahoo_remove_subaddress") {
			comps := strings.Split(user, "-")
			if len(comps) > 1 {
				user = strings.Join(comps[:len(comps)-1], "-")
			} else {
				user = comps[0]
			}
		}
		if user == "" {
			return false, nil
		}
		if t("all_lowercase") || t("yahoo_lowercase") {
			user = jsval.ToLower(user)
		}
	case in(yandexDomains, domain):
		if t("all_lowercase") || t("yandex_lowercase") {
			user = jsval.ToLower(user)
		}
		if t("yandex_convert_yandexru") {
			domain = "yandex.ru"
		}
	case t("all_lowercase"):
		user = jsval.ToLower(user)
	}
	return user + "@" + domain, nil
}
