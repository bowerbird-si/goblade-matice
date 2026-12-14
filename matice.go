package matice

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

var (
	// ErrLocaleNotFound matches PHP's LocaleTranslationsFileOrDirNotFoundException.
	ErrLocaleNotFound = errors.New("translations not found for locale")
	// ErrCacheWithoutHTML matches PHP's abort(400) when cache is requested without HTML.
	ErrCacheWithoutHTML = errors.New("cached translations require the HTML wrapper")
	// ErrDirectoryNotFound matches Symfony's DirectoryNotFoundException.
	ErrDirectoryNotFound = errors.New("translation directory does not exist")
	// ErrRead matches PHP's FileNotFoundException for unreadable data.
	ErrRead = errors.New("cannot read translations")
	// ErrInvalidCatalog matches malformed translation data that PHP rejects with TypeError.
	ErrInvalidCatalog = errors.New("catalogue must be a valid object or array within the depth limit")
	// ErrReservedKey identifies a key unsafe in the JavaScript Matice object.
	ErrReservedKey = errors.New("the __proto__ key is reserved")
	// ErrSymlink identifies a link below a trusted input or output root.
	ErrSymlink = errors.New("symbolic link below the configured root")
	// ErrDepth identifies a folder or only filter beyond the port's depth limit.
	ErrDepth = errors.New("translation path exceeds 64 levels")
	// ErrInputTooLarge identifies input over the byte limit imposed on PHP's generate operation.
	ErrInputTooLarge = errors.New("translation input exceeds the byte limit")
	// ErrTooManyEntries identifies a folder tree beyond the limit on PHP's Helpers tree.
	ErrTooManyEntries = errors.New("translation tree exceeds 200000 entries")
	// ErrInvalidArgument matches PHP's TypeError for an invalid directive argument.
	ErrInvalidArgument = errors.New("invalid @translations argument")
	// ErrInvalidCache identifies a file outside the permitted Matice object layout.
	ErrInvalidCache = errors.New("invalid generated translations file")
	// ErrWrite matches PHP's failure to write the generated file.
	ErrWrite = errors.New("cannot write generated translations")
)

// Config corresponds to PHP's config/matice.php. Use NewConfig for defaults.
type Config struct {
	// LangDirectory is the root directory containing locale folders and JSON/YAML files.
	LangDirectory string
	// JSONPaths lists additional directories scanned for top-level locale JSON/YAML files.
	JSONPaths []string
	// OutputRoot is the directory confining generated translation file writes and cache reads.
	OutputRoot string
	// GenerateTranslationsPath is the destination file written by GenerateFile and read as cache.
	GenerateTranslationsPath string
	// UseGeneratedTranslationsFileInProd enables serving the cached file when production mode is active.
	UseGeneratedTranslationsFileInProd bool
	// Only restricts exported namespaces to the listed locale or group paths.
	Only []string
	// Except excludes the listed locale or group paths from exported translations.
	Except []string
}

// NewConfig supplies PHP's default lang and generated-file paths under base.
// For example, NewConfig(".") uses lang and resources/assets/js in the app.
func NewConfig(base string) Config {
	if base == "" {
		base = "."
	}
	return Config{
		LangDirectory:                      filepath.Join(base, "lang"),
		OutputRoot:                         base,
		GenerateTranslationsPath:           filepath.Join(base, "resources/assets/js/matice_translations.js"),
		UseGeneratedTranslationsFileInProd: true,
	}
}

// GenerateOptions describes PHP's generate flags. The zero value emits inline
// HTML. Use JavaScript for standalone JS and omit its export with NoExport.
type GenerateOptions struct {
	// Locales restricts output to the named locales (plus the fallback locale). Nil selects all locales.
	Locales []string
	// Restrictions applies per-call Only and Except namespace filters.
	Restrictions Restrictions
	// JavaScript emits standalone JavaScript instead of an inline HTML <script> tag.
	JavaScript bool
	// UseCache serves the generated translations file when unfiltered HTML is requested.
	UseCache bool
	// NoExport omits the trailing ES module export statement in JavaScript mode.
	NoExport bool
	// Nonce sets the Content-Security-Policy nonce attribute on the emitted <script> tag.
	Nonce string
}

// ParseLocales parses PHP's comma-separated locale argument, for example
// ParseLocales("en, fr"). A nil result selects every locale.
func ParseLocales(text string) []string {
	text = strings.Map(func(r rune) rune {
		if strings.ContainsRune(" \t\n\v\f\r", r) {
			return -1
		}
		return r
	}, text)
	var locales []string
	for _, item := range strings.Split(text, ",") {
		if item != "" {
			locales = append(locales, item)
		}
	}
	return locales
}

// Translations is the ordered result of PHP's Matice::translations.
type Translations struct{ tree *array }

// JSON returns PHP's json_encode layout with script-safe string escaping.
// For example, an empty translation tree returns "[]".
func (t Translations) JSON() string {
	if t.tree == nil {
		return "[]"
	}
	return t.tree.json()
}

// Locales returns PHP's array_keys($translations), in export order.
func (t Translations) Locales() []string {
	if t.tree == nil {
		return nil
	}
	return slices.Clone(t.tree.keys)
}

// Matice is PHP's BladeTranslationsGenerator. Its methods may run concurrently.
type Matice struct {
	config   Config
	locale   string
	fallback string
	catalogs map[string][]byte
}

// New constructs PHP's BladeTranslationsGenerator with English defaults.
// For example, New(NewConfig(".")) reads locale files below ./lang.
func New(cfg Config) Matice {
	cfg.Only = slices.Clone(cfg.Only)
	cfg.Except = slices.Clone(cfg.Except)
	cfg.JSONPaths = slices.Clone(cfg.JSONPaths)
	return Matice{config: cfg, locale: "en", fallback: "en"}
}

// WithLocale returns the generator for PHP's app()->getLocale().
// For example, m.WithLocale("fr") writes Matice.locale as 'fr'.
func (m Matice) WithLocale(locale string) Matice {
	m.locale = locale
	return m
}

// WithFallbackLocale sets PHP's app.fallback_locale on a generator copy.
// For example, m.WithFallbackLocale("en") adds English to explicit selections.
func (m Matice) WithFallbackLocale(locale string) Matice {
	m.fallback = locale
	return m
}

// WithCatalog supplies structured Go values in place of PHP's locale JSON.
// For example, m.WithCatalog("en", map[string]string{"Hello": "Hello"}).
// Values are snapshotted as JSON and merged after on-disk input.
func (m Matice) WithCatalog(locale string, catalog any) (Matice, error) {
	if err := checkKey(locale); err != nil {
		return m, err
	}
	data, err := json.Marshal(catalog)
	if err != nil || !utf8.ValidString(locale) {
		return m, ErrInvalidCatalog
	}
	remaining := maxInput
	for key, existing := range m.catalogs {
		if key != locale {
			remaining -= len(existing)
		}
	}
	if len(data) > remaining {
		return m, ErrInputTooLarge
	}
	if _, err := parseJSONWithNegativeZero(data, maxJSONDepth, true); err != nil {
		return m, err
	}
	m.catalogs = maps.Clone(m.catalogs)
	if m.catalogs == nil {
		m.catalogs = make(map[string][]byte)
	}
	m.catalogs[locale] = data
	return m, nil
}

// List returns the unfiltered tree, like PHP's Lang::list().
// For example, m.List can inspect the locales available to a generator.
func (m Matice) List() (Translations, error) {
	l := loader{bytesLeft: maxInput, entriesLeft: maxEntries}
	tree, err := l.load(m.config, m.catalogs)
	return Translations{tree}, err
}

// Translations returns PHP's filtered translations($locales, $options).
// For example, m.Translations([]string{"fr"}, Restrictions{}) selects only fr.
func (m Matice) Translations(locales []string, filters Restrictions) (Translations, error) {
	all, err := m.List()
	if err != nil {
		return Translations{}, err
	}
	only, except := filters.Only, filters.Except
	if only == nil {
		only = m.config.Only
	}
	if except == nil {
		except = m.config.Except
	}
	tree, err := restrict(all.tree, locales, only, except)
	if err != nil {
		return Translations{}, err
	}
	if len(locales) == 0 {
		return Translations{tree}, nil
	}
	result := newArray()
	for _, name := range locales {
		value := tree.values[name]
		if value == nil {
			return Translations{}, fmt.Errorf("%w: %q", ErrLocaleNotFound, name)
		}
		result.set(name, value)
	}
	return Translations{result}, nil
}

// Generate writes PHP's Matice::generate result as a string.
// For example, m.Generate(GenerateOptions{}) renders the inline script.
func (m Matice) Generate(opts GenerateOptions) (string, error) {
	if opts.UseCache && opts.JavaScript {
		return "", ErrCacheWithoutHTML
	}
	if opts.UseCache && len(opts.Locales) == 0 && opts.Restrictions.empty() {
		file, hit, err := m.cached(opts.Nonce)
		if err != nil || hit {
			return file, err
		}
	}
	translations, err := m.Translations(selectLocales(opts.Locales, m.fallback), opts.Restrictions)
	if err != nil {
		return "", err
	}
	body := object(m.locale, m.fallback, translations.tree, opts.JavaScript && !opts.NoExport)
	if opts.JavaScript {
		return body, nil
	}
	return wrapHTML(body, opts.Nonce, false), nil
}

// GenerateFromBlade wraps PHP's generateFromBlade. For example,
// m.GenerateFromBlade(GenerateOptions{Nonce: nonce}) emits a nonce-bearing script.
func (m Matice) GenerateFromBlade(opts GenerateOptions) (string, error) {
	opts.JavaScript = false
	return m.Generate(opts)
}

func selectLocales(locales []string, fallback string) []string {
	if len(locales) == 0 {
		return nil
	}
	type localeKey struct {
		kind byte
		text string
	}
	seen := make(map[localeKey]bool)
	result := make([]string, 0, len(locales)+1)
	for _, locale := range append(slices.Clone(locales), fallback) {
		key := localeKey{text: locale}
		trimmed := strings.Trim(locale, " \t\n\v\f\r")
		if trimmed != "" && strings.Trim(trimmed, "+-0123456789.eE") == "" {
			if n, err := strconv.ParseInt(trimmed, 10, 64); err == nil {
				key = localeKey{'i', strconv.FormatInt(n, 10)}
			} else if f, err := strconv.ParseFloat(trimmed, 64); err == nil {
				if f == 0 {
					f = 0
				}
				fp := strconv.FormatFloat(f, 'f', -1, 64)
				if _, err := strconv.ParseInt(fp, 10, 64); err == nil {
					key = localeKey{'i', fp}
				} else {
					key = localeKey{'f', fp}
				}
			}
		}
		if !seen[key] {
			seen[key] = true
			result = append(result, locale)
		}
	}
	return result
}
