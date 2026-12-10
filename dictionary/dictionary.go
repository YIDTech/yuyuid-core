// Package dictionary provides simple message localization (i18n) backed by
// per-locale JSON files. Messages support {{param}} placeholders that are
// substituted at lookup time.
package dictionary

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"regexp"
	"strings"
	"sync"
)

type Locale string

const (
	LocaleID Locale = "id"
	LocaleEN Locale = "en"

	DefaultLocale = LocaleEN
)

//go:embed locales/*.json
var localeFS embed.FS

var localeFiles = map[Locale]string{
	LocaleID: "locales/id_ID.json",
	LocaleEN: "locales/en_US.json",
}

var (
	mu       sync.RWMutex
	messages = map[Locale]map[string]string{}
)

var placeholder = regexp.MustCompile(`{{\s*([\w.]+)\s*}}`)

func init() {
	for locale, file := range localeFiles {
		raw, err := localeFS.ReadFile(file)
		if err != nil {
			panic(fmt.Sprintf("dictionary: cannot read %s: %v", file, err))
		}
		table := map[string]string{}
		if err := json.Unmarshal(raw, &table); err != nil {
			panic(fmt.Sprintf("dictionary: cannot parse %s: %v", file, err))
		}
		messages[locale] = table
	}
}

type Params map[string]any

// Register merges custom message entries for a locale so services using
// yuyuid-core can add or override domain-specific translations.
func Register(locale Locale, entries map[string]string) {
	if len(entries) == 0 {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	table, ok := messages[locale]
	if !ok {
		table = map[string]string{}
		messages[locale] = table
	}
	for k, v := range entries {
		table[k] = v
	}
}

// RegisterJSON parses a JSON object of key->message translations and merges it
// into locale, allowing projects to override or extend core messages.
func RegisterJSON(locale Locale, raw []byte) error {
	table := map[string]string{}
	if err := json.Unmarshal(raw, &table); err != nil {
		return fmt.Errorf("dictionary: invalid JSON for locale %q: %w", locale, err)
	}
	Register(locale, table)
	return nil
}

// RegisterFS loads per-locale JSON files from fsys (e.g., an embed.FS or
// os.DirFS at project level) and merges them into the dictionary.
func RegisterFS(fsys fs.FS, files map[Locale]string) error {
	for locale, path := range files {
		raw, err := fs.ReadFile(fsys, path)
		if err != nil {
			return fmt.Errorf("dictionary: cannot read %s: %w", path, err)
		}
		if err := RegisterJSON(locale, raw); err != nil {
			return fmt.Errorf("dictionary: cannot parse %s: %w", path, err)
		}
	}
	return nil
}

// MustRegisterFS is like RegisterFS but panics on error, intended for init().
func MustRegisterFS(fsys fs.FS, files map[Locale]string) {
	if err := RegisterFS(fsys, files); err != nil {
		panic(err)
	}
}

func Has(locale Locale) bool {
	mu.RLock()
	defer mu.RUnlock()
	_, ok := messages[locale]
	return ok
}

func T(locale Locale, key string, params Params) string {
	mu.RLock()
	table, ok := messages[locale]
	if !ok {
		table = messages[DefaultLocale]
	}

	text, ok := table[key]
	if !ok {
		if def, found := messages[DefaultLocale][key]; found {
			text = def
		} else {
			mu.RUnlock()
			return key
		}
	}
	mu.RUnlock()

	if len(params) == 0 {
		return text
	}

	return placeholder.ReplaceAllStringFunc(text, func(token string) string {
		name := strings.TrimSpace(placeholder.FindStringSubmatch(token)[1])
		if v, ok := params[name]; ok {
			return fmt.Sprint(v)
		}
		return token
	})
}
