package server

import (
	"embed"
	"encoding/json"
	"net/http"
	"strings"
)

//go:embed locales/en/errors.json locales/zh/errors.json
var errorLocaleFS embed.FS

// ErrorLocale is the default error catalog locale when a request does not
// specify X-Locale or Accept-Language.
var ErrorLocale = "en"

var (
	errorCatalogEn = loadErrorCatalog("locales/en/errors.json")
	errorCatalogZh = loadErrorCatalog("locales/zh/errors.json")
)

func loadErrorCatalog(path string) map[string]string {
	data, err := errorLocaleFS.ReadFile(path)
	if err != nil {
		return map[string]string{}
	}
	var out map[string]string
	if err := json.Unmarshal(data, &out); err != nil {
		return map[string]string{}
	}
	return out
}

// RequestLocale resolves the preferred locale ("en" or "zh") from the HTTP
// request headers (X-Locale takes precedence over Accept-Language).
func RequestLocale(r *http.Request) string {
	if r == nil {
		return ErrorLocale
	}
	if x := strings.ToLower(strings.TrimSpace(r.Header.Get("X-Locale"))); x != "" {
		if strings.HasPrefix(x, "zh") {
			return "zh"
		}
		if strings.HasPrefix(x, "en") {
			return "en"
		}
	}
	if al := strings.ToLower(r.Header.Get("Accept-Language")); al != "" {
		if strings.HasPrefix(strings.TrimSpace(al), "zh") {
			return "zh"
		}
		if strings.HasPrefix(strings.TrimSpace(al), "en") {
			return "en"
		}
	}
	return ErrorLocale
}

// ErrMsg returns the localized error message for the given key.
// If the key is not found in the requested locale, it falls back to the other
// locale and finally to the key itself.
func ErrMsg(key, lang string) string {
	if lang == "" {
		lang = ErrorLocale
	}
	if strings.HasPrefix(strings.ToLower(lang), "zh") {
		if msg, ok := errorCatalogZh[key]; ok && msg != "" {
			return msg
		}
		if msg, ok := errorCatalogEn[key]; ok && msg != "" {
			return msg
		}
		return key
	}
	if msg, ok := errorCatalogEn[key]; ok && msg != "" {
		return msg
	}
	if msg, ok := errorCatalogZh[key]; ok && msg != "" {
		return msg
	}
	return key
}

// SetErrorLocale sets the default error locale (used when lang is empty).
func SetErrorLocale(lang string) {
	if strings.HasPrefix(strings.ToLower(lang), "zh") {
		ErrorLocale = "zh"
	} else {
		ErrorLocale = "en"
	}
}

// writeErrLoc writes a JSON error response localized using the request headers.
func writeErrLoc(w http.ResponseWriter, r *http.Request, code int, key string) {
	writeErr(w, code, ErrMsg(key, RequestLocale(r)))
}

// writeErrLocSuffix writes a localized message followed by ": " + suffix.
func writeErrLocSuffix(w http.ResponseWriter, r *http.Request, code int, key, suffix string) {
	msg := ErrMsg(key, RequestLocale(r))
	if suffix != "" {
		msg = msg + ": " + suffix
	}
	writeErr(w, code, msg)
}
