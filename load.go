package matice

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

const (
	maxInput       = 32 << 20
	maxCache       = 6 * maxInput
	maxEntries     = 200_000
	maxFolderDepth = 64
	maxJSONDepth   = 128
)

type loader struct {
	bytesLeft   int64
	entriesLeft int
}

func (l *loader) load(cfg Config, catalogs map[string][]byte) (*array, error) {
	tree := newArray()
	if cfg.LangDirectory != "" {
		if err := l.loadRoot(tree, cfg.LangDirectory, true); err != nil {
			return nil, err
		}
	}
	seen := map[string]bool{}
	if cfg.LangDirectory != "" {
		seen[filepath.Clean(cfg.LangDirectory)] = true
	}
	for _, path := range cfg.JSONPaths {
		path = filepath.Clean(path)
		if !seen[path] {
			seen[path] = true
			if err := l.loadRoot(tree, path, false); err != nil {
				return nil, err
			}
		}
	}
	locales := make([]string, 0, len(catalogs))
	for locale := range catalogs {
		locales = append(locales, locale)
	}
	sort.Strings(locales)
	for _, locale := range locales {
		data := catalogs[locale]
		if int64(len(data)) > l.bytesLeft {
			return nil, ErrInputTooLarge
		}
		l.bytesLeft -= int64(len(data))
		group, err := parseJSONWithNegativeZero(data, maxJSONDepth, true)
		if err != nil {
			return nil, fmt.Errorf("catalogue %q: %w", locale, err)
		}
		mergeLocale(tree, locale, group)
	}
	return tree, nil
}

func (l *loader) loadRoot(tree *array, path string, lang bool) error {
	root, err := os.OpenRoot(path)
	if err != nil {
		if !lang && os.IsNotExist(err) {
			return nil
		}
		if os.IsNotExist(err) || isNonDirectory(path) {
			return fmt.Errorf("%w: %q", ErrDirectoryNotFound, path)
		}
		return fmt.Errorf("%w: %w", ErrRead, err)
	}
	defer root.Close()
	entries, err := l.list(root, ".")
	if err != nil {
		return err
	}
	if lang {
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			locale := entry.Name()
			if err := checkKey(locale); err != nil {
				return err
			}
			group, err := l.folder(root, locale, 0)
			if err != nil {
				return err
			}
			tree.set(locale, group)
		}
	}
	for _, entry := range entries {
		locale, ext := splitName(entry.Name())
		if !entry.Type().IsRegular() || !catalogExtension(ext) {
			continue
		}
		if err := checkKey(locale); err != nil {
			return err
		}
		values, err := l.catalog(root, entry.Name(), ext)
		if err != nil {
			return err
		}
		mergeLocale(tree, locale, values)
	}
	return nil
}

func isNonDirectory(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func mergeLocale(tree *array, locale string, values *array) {
	prior, ok := tree.values[locale].(*array)
	if !ok {
		prior = newArray()
	}
	tree.set(locale, merge(prior, values))
}

func (l *loader) list(root *os.Root, path string) ([]fs.DirEntry, error) {
	dir, err := root.Open(path)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrRead, err)
	}
	defer dir.Close()
	var entries []fs.DirEntry
	for {
		batch, err := dir.ReadDir(256)
		for _, entry := range batch {
			if l.entriesLeft == 0 {
				return nil, ErrTooManyEntries
			}
			l.entriesLeft--
			name := entry.Name()
			if strings.HasPrefix(name, ".") {
				continue
			}
			if !utf8.ValidString(name) || name != filepath.Base(name) || !filepath.IsLocal(name) {
				return nil, fmt.Errorf("%w: invalid entry name", ErrRead)
			}
			entries = append(entries, entry)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrRead, err)
		}
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	for _, entry := range entries {
		if entry.Type()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("%w: %q", ErrSymlink, filepath.Join(path, entry.Name()))
		}
	}
	return entries, nil
}

func (l *loader) folder(root *os.Root, path string, depth int) (*array, error) {
	if depth > maxFolderDepth {
		return nil, fmt.Errorf("%w: %q", ErrDepth, path)
	}
	entries, err := l.list(root, path)
	if err != nil {
		return nil, err
	}
	directories := make(map[string]bool)
	for _, entry := range entries {
		if entry.IsDir() {
			directories[entry.Name()] = true
		}
	}
	folders := make(map[string]*array)
	tree := newArray()
	for _, entry := range entries {
		name := entry.Name()
		stem, ext := splitName(name)
		if err := checkKey(stem); err != nil {
			return nil, err
		}
		group := folders[stem]
		if group == nil && directories[stem] {
			group, err = l.folder(root, filepath.Join(path, stem), depth+1)
			if err != nil {
				return nil, err
			}
			folders[stem] = group
		}
		if group == nil {
			group = newArray()
		}
		if entry.Type().IsRegular() && catalogExtension(ext) {
			catalog, err := l.catalog(root, filepath.Join(path, name), ext)
			if err != nil {
				return nil, err
			}
			group = merge(group, catalog)
		}
		tree.set(stem, group)
	}
	return tree, nil
}

func splitName(name string) (string, string) {
	if i := strings.LastIndexByte(name, '.'); i > 0 {
		return name[:i], name[i:]
	}
	return name, ""
}

func checkKey(key string) error {
	if key == "__proto__" {
		return ErrReservedKey
	}
	return nil
}

func catalogExtension(ext string) bool {
	return ext == ".json" || ext == ".yaml" || ext == ".yml"
}

func (l *loader) catalog(root *os.Root, path, ext string) (*array, error) {
	data, err := readRegular(root, path, l.bytesLeft)
	if err != nil {
		return nil, err
	}
	l.bytesLeft -= int64(len(data))
	var result *array
	if ext == ".json" {
		result, err = parseJSON(data, maxJSONDepth)
	} else {
		result, err = parseYAML(data)
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %q", err, path)
	}
	return result, nil
}

func readRegular(root *os.Root, path string, limit int64) ([]byte, error) {
	info, err := root.Lstat(path)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrRead, err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("%w: %q", ErrSymlink, path)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%w: %q is not a regular file", ErrRead, path)
	}
	if info.Size() > limit {
		return nil, fmt.Errorf("%w: %q", ErrInputTooLarge, path)
	}
	f, err := root.Open(path)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrRead, err)
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrRead, err)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%w: %q", ErrInputTooLarge, path)
	}
	return data, nil
}
