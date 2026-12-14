package matice

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade/translate"
)

type fixtureFile[T any] struct {
	Cases []T
}

type fixture struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Out     any    `json:"out,omitempty"`
	Class   string `json:"class,omitempty"`
	Message string `json:"message,omitempty"`
	Status  *int   `json:"status,omitempty"`
}

type difference struct {
	Reason string          `json:"reason"`
	PHP    json.RawMessage `json:"php"`
	Go     json.RawMessage `json:"go"`
}

type fixtureCase struct {
	ID         string
	Tree       string
	LangIsFile bool `json:"lang_is_file"`
	App        request
	Requests   []request
	Config     struct {
		LangDirectory string `json:"lang_directory"`
		Output        string `json:"generate_translations_path"`
		UseCache      *bool  `json:"use_generated_translations_file_in_prod"`
		Only, Except  []string
		JSONPaths     []string `json:"json_paths"`
	}
	Locales    any
	Options    map[string]any
	WrapInHTML *bool `json:"wrap_in_html"`
	HasExport  *bool `json:"has_export"`
	UseCache   bool  `json:"use_cache"`
	NoExport   bool  `json:"no_export"`
	Cache      *struct {
		Generated bool
		AsDir     bool `json:"as_dir"`
		NoExport  bool `json:"no_export"`
		Content   string
	} `json:"cached"`
	CompileOnly bool `json:"compile_only"`
	Oxblade     string
	Data        map[string]any
}

type request struct {
	Locale   *string
	Fallback *string `json:"fallback_locale"`
	Env      string
}

func (r request) generator(cfg Config) Matice {
	m := New(cfg)
	if r.Locale != nil {
		m = m.WithLocale(*r.Locale)
	}
	if r.Fallback != nil {
		m = m.WithFallbackLocale(*r.Fallback)
	}
	return m
}

func readFixture[T any](t *testing.T, path string) T {
	t.Helper()
	data, err := os.ReadFile(path)
	must(t, err)
	var result T
	must(t, json.Unmarshal(data, &result))
	return result
}

func must(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func (c fixtureCase) setup(t *testing.T) (Matice, string, string) {
	t.Helper()
	base := t.TempDir()
	if c.Tree != "" {
		from := filepath.Join("testdata/lang", c.Tree)
		must(t, filepath.WalkDir(from, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(from, path)
			if err != nil {
				return err
			}
			to := filepath.Join(base, rel)
			if entry.IsDir() {
				return os.MkdirAll(to, 0o755)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if prefix, ok := strings.CutSuffix(to, ".php.json"); ok {
				if strings.HasPrefix(c.ID, "diff-") {
					to = prefix + ".php"
					data = []byte("<?php\n\nreturn [];\n")
				} else {
					to = prefix + ".json"
				}
			}
			return os.WriteFile(to, data, 0o600)
		}))
		if c.Tree == "symlink" {
			for _, name := range []string{"fr", "link"} {
				if err := os.Symlink("real", filepath.Join(base, "lang", name)); err != nil {
					t.Fatalf("create symlink fixture %q: %v", name, err)
				}
			}
		}
		if c.Tree == "quirks" {
			// Go module zips reject committed path elements ending in '.'; create
			// the trailing-dot quirk fixture inside the temporary test directory.
			must(t, os.WriteFile(filepath.Join(base, "lang", "en", "trailing.dot."), []byte("{}\n"), 0o600))
		}
	}
	cfg := NewConfig(base)
	if c.LangIsFile {
		must(t, os.WriteFile(cfg.LangDirectory, []byte("not a directory\n"), 0o600))
	}
	cfg.GenerateTranslationsPath = filepath.Join(base, "out/matice_translations.js")
	if c.Config.LangDirectory != "" {
		cfg.LangDirectory = filepath.Join(base, c.Config.LangDirectory)
	}
	if c.Config.Output != "" {
		cfg.GenerateTranslationsPath = filepath.Join(base, c.Config.Output)
	}
	if c.Config.UseCache != nil {
		cfg.UseGeneratedTranslationsFileInProd = *c.Config.UseCache
	}
	cfg.Only, cfg.Except = c.Config.Only, c.Config.Except
	for _, path := range c.Config.JSONPaths {
		cfg.JSONPaths = append(cfg.JSONPaths, filepath.Join(base, path))
	}
	m := c.App.generator(cfg)
	if cache := c.Cache; cache != nil {
		path := cfg.GenerateTranslationsPath
		switch {
		case cache.AsDir:
			must(t, os.MkdirAll(path, 0o755))
		case cache.Generated:
			_, err := m.GenerateFile(!cache.NoExport)
			must(t, err)
		default:
			must(t, os.MkdirAll(filepath.Dir(path), 0o755))
			must(t, os.WriteFile(path, []byte(cache.Content), 0o600))
		}
	}
	return m, base, cfg.GenerateTranslationsPath
}

func (c fixtureCase) replay(t *testing.T, group string) map[string]any {
	t.Helper()
	m, base, path := c.setup(t)
	opts := GenerateOptions{UseCache: c.UseCache, NoExport: c.HasExport != nil && !*c.HasExport}
	opts.JavaScript = c.WrapInHTML != nil && !*c.WrapInHTML
	var err error
	opts.Locales, err = directiveLocales(c.Locales)
	must(t, err)
	for name, value := range c.Options {
		if n, ok := value.(float64); ok {
			value = int64(n)
		}
		must(t, setOption(&opts, name, value, false))
	}
	var out any
	switch group {
	case "translations":
		tree, loadErr := m.Translations(opts.Locales, opts.Restrictions)
		out, err = map[string]any{"json": tree.JSON()}, loadErr
	case "generate":
		out, err = m.Generate(opts)
	case "command":
		var stdout bytes.Buffer
		err = m.RunGenerate(&stdout, c.NoExport)
		if err == nil {
			data, readErr := os.ReadFile(path)
			must(t, readErr)
			out = map[string]any{"status": 0, "output": strings.ReplaceAll(stdout.String(), base, "<base>"), "file": string(data)}
		}
	case "directive":
		out, err = c.render(t, m, path)
	default:
		t.Fatal("unknown fixture group", group)
	}
	if err != nil {
		var kind string
		for _, candidate := range []struct {
			err  error
			name string
		}{
			{ErrLocaleNotFound, "LocaleNotFound"}, {ErrCacheWithoutHTML, "CacheWithoutHTML"},
			{ErrDirectoryNotFound, "DirectoryNotFound"}, {ErrRead, "Read"},
			{ErrInvalidCatalog, "InvalidCatalog"}, {ErrReservedKey, "ReservedKey"},
			{ErrSymlink, "Symlink"}, {ErrInvalidArgument, "InvalidArgument"},
		} {
			if errors.Is(err, candidate.err) {
				kind = candidate.name
				break
			}
		}
		if kind == "" {
			t.Fatalf("unexpected Go error: %v", err)
		}
		return map[string]any{"kind": "error", "class": kind, "message": strings.ReplaceAll(err.Error(), base, "<base>")}
	}
	return map[string]any{"kind": "output", "out": out}
}

func (c fixtureCase) render(t *testing.T, m Matice, path string) (any, error) {
	t.Helper()
	template := strings.ReplaceAll(c.Oxblade, "(None)", "(null)")
	opts := []goblade.Option{BladeOption(m, c.App.Env == "production")}
	pages := []string{}
	if c.CompileOnly {
		// SelectRegion compiles and resolves the view without running its directives.
		views := goblade.MemoryLoader(map[string]string{"page": "@region('probe')\n" + template + "\n@endregion"})
		blade := goblade.New(append(opts, goblade.WithLoader(views), goblade.WithRegionView("page"))...)
		key, err := blade.TrustedView("page")
		must(t, err)
		_, err = blade.SelectRegion(key, "probe")
		must(t, err)
	} else {
		blade := goblade.New(opts...)
		requests := c.Requests
		if len(requests) == 0 {
			requests = []request{{}}
		}
		for _, request := range requests {
			ctx := t.Context()
			if request.Locale != nil {
				ctx = translate.WithLocale(ctx, *request.Locale)
			}
			html, err := blade.RenderString(template, c.Data, goblade.WithContext(ctx))
			if err != nil {
				return nil, err
			}
			pages = append(pages, html)
		}
	}
	var file any
	if data, err := os.ReadFile(path); err == nil {
		file = string(data)
	} else if !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return map[string]any{"html": pages, "file": file}, nil
}

func TestPHPConformance(t *testing.T) {
	diffs := readFixture[map[string]difference](t, "testdata/go-differences.json")
	const expectedCount = 223
	count, pinned := 0, 0
	for _, group := range []string{"translations", "generate", "directive", "command"} {
		inputs := readFixture[fixtureFile[fixtureCase]](t, "testdata/cases/"+group+".json").Cases
		fixtures := readFixture[fixtureFile[json.RawMessage]](t, "testdata/conformance/"+group+".json").Cases
		byID := make(map[string]json.RawMessage)
		for _, raw := range fixtures {
			var f fixture
			must(t, json.Unmarshal(raw, &f))
			if byID[f.ID] != nil {
				t.Fatalf("duplicate fixture %s/%s", group, f.ID)
			}
			byID[f.ID] = raw
		}
		for _, input := range inputs {
			name := group + "/" + input.ID
			raw := byID[input.ID]
			if raw == nil {
				t.Fatalf("no fixture for %s", name)
			}
			delete(byID, input.ID)
			count++
			difference, hasPin := diffs[name]
			if hasPin {
				pinned++
				delete(diffs, name)
			}
			t.Run(name, func(t *testing.T) {
				got := comparableJSON(t, input.replay(t, group))
				var php, want any
				must(t, json.Unmarshal(raw, &php))
				if hasPin {
					var pinnedPHP any
					must(t, json.Unmarshal(difference.PHP, &pinnedPHP))
					if difference.Reason == "" || !reflect.DeepEqual(php, pinnedPHP) {
						t.Fatal("the full PHP outcome no longer matches the difference pin")
					}
					must(t, json.Unmarshal(difference.Go, &want))
				} else {
					want = php
					delete(want.(map[string]any), "id")
				}
				if !reflect.DeepEqual(got, want) {
					data, err := json.Marshal(got)
					must(t, err)
					t.Errorf("Go outcome differs for %s\nGOT %s", name, data)
				}
			})
		}
		if len(byID) != 0 {
			t.Fatalf("%s has %d unused fixtures", group, len(byID))
		}
	}
	if count != expectedCount || len(diffs) != 0 {
		t.Fatalf("replayed %d/%d fixtures with %d unused pins", count, expectedCount, len(diffs))
	}
	t.Logf("replayed %d PHP fixtures, including %d exact difference pins", count, pinned)
}

func comparableJSON(t *testing.T, v any) any {
	t.Helper()
	raw, err := json.Marshal(v)
	must(t, err)
	var out any
	must(t, json.Unmarshal(raw, &out))
	return out
}
