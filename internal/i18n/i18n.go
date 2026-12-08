// Package i18n is the single source of truth for the languages the Pigeon
// web UI ships. The server validates settings against it and the client
// mirrors it through the generated LANGS array in web/app/i18n.js.
package i18n

import "strings"

// Lang describes one supported UI language.
//
// Code and Locale deliberately differ: Code is what the settings table and
// localStorage store, while Locale is the BCP-47 tag handed to Intl and to
// document.documentElement.lang. Fy is the argument the local `fy` translator
// expects, which follows neither convention (Traditional Chinese is "tw").
type Lang struct {
	Code   string `json:"code"`
	Label  string `json:"label"`  // native name, never translated
	Locale string `json:"locale"` // BCP-47 for Intl and documentElement.lang
	Fy     string `json:"-"`      // fy translator argument
	Docs   string `json:"docs"`   // docs-site prefix; "" for every language but Chinese
	RTL    bool   `json:"rtl"`    // reserved; no RTL language ships yet
}

// Supported lists every language the UI can display, in picker order.
//
// The docs site is only published in English and Chinese, so every language
// but zh links to the English docs.
var Supported = []Lang{
	{Code: "en", Label: "English", Locale: "en", Fy: "en", Docs: ""},
	{Code: "zh", Label: "简体中文", Locale: "zh-CN", Fy: "zh", Docs: "zh"},
	{Code: "zh-TW", Label: "繁體中文", Locale: "zh-TW", Fy: "tw", Docs: ""},
	{Code: "es", Label: "Español", Locale: "es", Fy: "es", Docs: ""},
	{Code: "hi", Label: "हिन्दी", Locale: "hi", Fy: "hi", Docs: ""},
	{Code: "pt", Label: "Português (Brasil)", Locale: "pt-BR", Fy: "pt", Docs: ""},
	{Code: "ru", Label: "Русский", Locale: "ru", Fy: "ru", Docs: ""},
	{Code: "ja", Label: "日本語", Locale: "ja", Fy: "ja", Docs: ""},
	{Code: "de", Label: "Deutsch", Locale: "de", Fy: "de", Docs: ""},
	{Code: "fr", Label: "Français", Locale: "fr", Fy: "fr", Docs: ""},
	{Code: "tr", Label: "Türkçe", Locale: "tr", Fy: "tr", Docs: ""},
	{Code: "ko", Label: "한국어", Locale: "ko", Fy: "ko", Docs: ""},
	{Code: "it", Label: "Italiano", Locale: "it", Fy: "it", Docs: ""},
	{Code: "id", Label: "Bahasa Indonesia", Locale: "id", Fy: "id", Docs: ""},
}

// Default is the language used when the stored value is missing or unknown.
const Default = "en"

// Get returns the entry for code.
func Get(code string) (Lang, bool) {
	for _, l := range Supported {
		if l.Code == code {
			return l, true
		}
	}
	return Lang{}, false
}

// Valid reports whether code names a supported language.
func Valid(code string) bool {
	_, ok := Get(code)
	return ok
}

// CodesCSV lists every supported code, for error messages.
func CodesCSV() string {
	codes := make([]string, len(Supported))
	for i, l := range Supported {
		codes[i] = l.Code
	}
	return strings.Join(codes, ", ")
}
