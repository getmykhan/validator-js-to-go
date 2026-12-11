// Package lib_ismailtouri ports src/lib/isMailtoURI.js.
package lib_ismailtouri

import (
	"strings"

	"validator/lib_isemail"
	"validator/lib_trim"
	"validator/lib_util_assertString"
)

// parseMailtoQueryString returns the cc and bcc values, or ok=false when the query is not allowed.
func parseMailtoQueryString(qs string) (cc, bcc string, ok bool) {
	allowed := map[string]bool{"subject": true, "body": true, "cc": true, "bcc": true}
	params := strings.Split(qs, "&")
	if len(params) > 4 {
		return "", "", false
	}
	for _, q := range params {
		kv := strings.Split(q, "=")
		key := kv[0]
		value := ""
		if len(kv) > 1 {
			value = kv[1]
		}
		if key != "" && !allowed[key] {
			return "", "", false
		}
		if value != "" && key == "cc" {
			cc = value
		}
		if value != "" && key == "bcc" {
			bcc = value
		}
		if key != "" {
			delete(allowed, key)
		}
	}
	return cc, bcc, true
}

// IsMailtoURI ports isMailtoURI(url, options): every address in the to, cc and bcc lists must be a valid email.
func IsMailtoURI(url any, opts ...any) (bool, error) {
	if err := lib_util_assertString.AssertString(url); err != nil {
		return false, err
	}
	u := url.(string)
	if !strings.HasPrefix(u, "mailto:") {
		return false, nil
	}
	rest := strings.SplitN(strings.Replace(u, "mailto:", "", 1), "?", -1)
	to, qs := rest[0], ""
	if len(rest) > 1 {
		qs = rest[1]
	}
	if to == "" && qs == "" {
		return true, nil
	}
	cc, bcc, ok := parseMailtoQueryString(qs)
	if !ok {
		return false, nil
	}
	for _, email := range strings.Split(to+","+cc+","+bcc, ",") {
		email, err := lib_trim.Trim(email, " ")
		if err != nil {
			return false, err
		}
		if email != "" {
			valid, err := lib_isemail.IsEmail(email, opts...)
			if err != nil || !valid {
				return false, err
			}
		}
	}
	return true, nil
}
