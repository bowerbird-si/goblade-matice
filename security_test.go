package matice

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"

	"github.com/bowerbird-si/goblade"
	"golang.org/x/net/html"
)

func TestScriptBoundaries(t *testing.T) {
	const payload = "\"'\\</sCrIpT><script>unexpected</script><!-- -->\u2028\u2029"
	const nonce = `" onload="bad" <&>'`
	m, err := New(Config{}).WithCatalog("en", map[string]string{payload: payload})
	must(t, err)
	m = m.WithLocale(payload).WithFallbackLocale(payload)
	blade := goblade.New(BladeOption(m, false))
	ctx := WithNonce(t.Context(), nonce)
	page, err := blade.RenderString(`@translations<p id="after">after</p>`, nil, goblade.WithContext(ctx))
	must(t, err)
	script, gotNonce, scripts, following := scriptParts(t, page)
	if scripts != 1 || !following || gotNonce != nonce {
		t.Fatalf("scripts=%d following=%t nonce=%q", scripts, following, gotNonce)
	}
	for _, forbidden := range []string{"</script", "<script", "\u2028", "\u2029", "<!-- -->"} {
		if strings.Contains(strings.ToLower(script), forbidden) {
			t.Fatalf("unexpected %q in script: %s", forbidden, script)
		}
	}
	for _, escape := range []string{`<\/sCrIpT>`, `\u003C!--`, `\u2028\u2029`} {
		if !strings.Contains(script, escape) {
			t.Fatalf("missing %q in %s", escape, script)
		}
	}
}

func scriptParts(t *testing.T, input string) (text, nonce string, scripts int, after bool) {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(input))
	must(t, err)
	var visit func(*html.Node)
	visit = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "script" {
			scripts++
			if n.FirstChild != nil {
				text = n.FirstChild.Data
			}
			for _, a := range n.Attr {
				switch a.Key {
				case "nonce":
					nonce = a.Val
				case "id":
					if a.Val != "matice-translations" {
						t.Errorf("unexpected script ID %q", a.Val)
					}
				default:
					t.Errorf("unexpected script attribute %q", a.Key)
				}
			}
		}
		if n.Type == html.ElementNode && n.Data == "p" {
			after = true
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			visit(child)
		}
	}
	visit(doc)
	return
}

func TestPathConfinement(t *testing.T) {
	base, outside := t.TempDir(), t.TempDir()
	cfg := NewConfig(base)
	secret := filepath.Join(outside, "secret.json")
	writeTestFile(t, secret, `{"private":"outside"}`)
	link := filepath.Join(cfg.LangDirectory, "en.json")
	must(t, os.MkdirAll(filepath.Dir(link), 0o755))
	if err := os.Symlink(secret, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	_, err := New(cfg).List()
	expectError(t, err, ErrSymlink)
	must(t, os.Remove(link))
	writeTestFile(t, filepath.Join(cfg.LangDirectory, "en.json"), `{"Hello":"inside"}`)
	_, err = New(cfg).Translations([]string{"../../secret"}, Restrictions{})
	expectError(t, err, ErrLocaleNotFound)

	cfg.GenerateTranslationsPath = filepath.Join(base, "out", "translations.js")
	must(t, os.Symlink(outside, filepath.Dir(cfg.GenerateTranslationsPath)))
	_, err = New(cfg).GenerateFile(true)
	expectError(t, err, ErrSymlink)
	_, err = New(cfg).Generate(GenerateOptions{UseCache: true})
	expectError(t, err, ErrSymlink)
	if _, err := os.Stat(filepath.Join(outside, "translations.js")); !os.IsNotExist(err) {
		t.Fatalf("unexpected outside generated file: %v", err)
	}

	must(t, os.Remove(filepath.Dir(cfg.GenerateTranslationsPath)))
	must(t, os.Mkdir(filepath.Dir(cfg.GenerateTranslationsPath), 0o755))
	must(t, os.Symlink(secret, cfg.GenerateTranslationsPath))
	_, err = New(cfg).GenerateFile(true)
	expectError(t, err, ErrSymlink)

	cfg.GenerateTranslationsPath = outside + "/out.js"
	_, err = New(cfg).GenerateFile(true)
	expectError(t, err, ErrWrite)
	cfg.GenerateTranslationsPath = base + "/out/../out.js"
	_, err = New(cfg).GenerateFile(true)
	expectError(t, err, ErrWrite)
	data, err := os.ReadFile(secret)
	must(t, err)
	if string(data) != `{"private":"outside"}` {
		t.Fatalf("outside file changed: %q", data)
	}
}

func TestLimitsAndReservedKeys(t *testing.T) {
	cfg := NewConfig(t.TempDir())
	file := filepath.Join(cfg.LangDirectory, "en", "limit.json")
	writeTestFile(t, file, "{}")
	must(t, os.Truncate(file, maxInput+1))
	_, err := New(cfg).List()
	expectError(t, err, ErrInputTooLarge)
	must(t, os.Remove(file))

	folder := filepath.Join(cfg.LangDirectory, "en", strings.Repeat("x/", maxFolderDepth+1))
	must(t, os.MkdirAll(folder, 0o755))
	_, err = New(cfg).List()
	expectError(t, err, ErrDepth)

	m, err := New(Config{}).WithCatalog("en", map[string]string{"title": "hello"})
	must(t, err)
	_, err = m.Translations(nil, Restrictions{Only: []string{"en/" + strings.Repeat("nested/", 65) + "value"}})
	expectError(t, err, ErrDepth)
	_, err = m.Translations(nil, Restrictions{Only: []string{"en/__proto__"}})
	expectError(t, err, ErrReservedKey)

	_, err = parseJSON([]byte(`{"a":"\ud800"}`), maxJSONDepth)
	expectError(t, err, ErrInvalidCatalog)
	_, err = parseJSON([]byte(`{"a":"\ud83d\ude00"}`), maxJSONDepth)
	must(t, err)
}

func TestCacheValidation(t *testing.T) {
	cfg := NewConfig(t.TempDir())
	writeTestFile(t, filepath.Join(cfg.LangDirectory, "en.json"), `{"message":"fresh"}`)
	m := New(cfg).WithLocale("fr")
	// The comment is discarded and the JSON data is encoded again.
	valid := "/* </script><script> */\nconst Matice = {\n  locale: 'de',\n  fallbackLocale: 'en',\n  translations: {\"en\":{\"message\":\"<!-- <script> </script> export {Matice}\"}}\n}\n\nexport {Matice}\n"
	writeTestFile(t, cfg.GenerateTranslationsPath, valid)
	page, err := m.Generate(GenerateOptions{UseCache: true, Nonce: "trusted"})
	must(t, err)
	if !strings.Contains(page, "Using cached translations") || !strings.Contains(page, "locale: 'fr'") ||
		!strings.Contains(page, "export {Matice}") || strings.Count(page, "<script") != 1 {
		t.Fatalf("unexpected cached page: %s", page)
	}
	writeTestFile(t, cfg.GenerateTranslationsPath, valid+"alert(1)")
	page, err = m.Generate(GenerateOptions{UseCache: true})
	must(t, err)
	if strings.Contains(page, "Using cached translations") || !strings.Contains(page, "fresh") {
		t.Fatalf("expected inline fallback: %s", page)
	}
}

func TestConcurrentGeneration(t *testing.T) {
	cfg := NewConfig(t.TempDir())
	writeTestFile(t, filepath.Join(cfg.LangDirectory, "en.json"), `{"message":"hello"}`)
	m := New(cfg)
	_, err := m.GenerateFile(true)
	must(t, err)
	var wg sync.WaitGroup
	for range 12 {
		wg.Go(func() {
			for range 8 {
				if _, err := m.GenerateFile(true); err != nil {
					t.Error(err)
					return
				}
				page, err := m.Generate(GenerateOptions{UseCache: true})
				if err != nil || !strings.Contains(page, "Using cached translations") || !strings.Contains(page, `"message":"hello"`) {
					t.Errorf("reader saw %q, %v", page, err)
					return
				}
			}
		})
	}
	wg.Wait()
	entries, err := os.ReadDir(filepath.Dir(cfg.GenerateTranslationsPath))
	must(t, err)
	if len(entries) != 1 {
		t.Fatalf("output directory has %d entries", len(entries))
	}
}

func FuzzCatalogScript(f *testing.F) {
	f.Add(false, []byte(`{"a":"<!-- <script> </script> \u2028 \u2029"}`))
	f.Add(false, []byte(`{"__proto__":{}}`))
	f.Add(true, []byte("a: '<!-- <script> </script>'\n"))
	f.Add(true, []byte("alias: &a [1]\nreused: *a\n"))
	f.Fuzz(func(t *testing.T, yaml bool, data []byte) {
		if len(data) > 256<<10 {
			t.Skip()
		}
		var tree *array
		var err error
		if yaml {
			tree, err = parseYAML(data)
		} else {
			tree, err = parseJSON(data, maxJSONDepth)
		}
		if err != nil {
			return
		}
		obj := object("en", "en", tree, false)
		script, _, scripts, following := scriptParts(t, wrapHTML(obj, "", false)+"<p>after</p>")
		if scripts != 1 || !following || !strings.Contains(script, obj) {
			t.Fatal("object changed the HTML boundary")
		}
	})
}

func FuzzGeneratedFile(f *testing.F) {
	f.Add("fr'x", []byte(header+"const Matice = {\n  locale: 'en',\n  fallbackLocale: 'en',\n  translations: []\n}\n"))
	f.Add("</SCRIPT>\u2029", []byte("/* unterminated"))
	f.Fuzz(func(t *testing.T, locale string, data []byte) {
		if len(data)+len(locale) > 256<<10 || !utf8.ValidString(locale) {
			t.Skip()
		}
		fallback, tree, export, err := parseCache(data)
		if err != nil {
			return
		}
		object := object(locale, fallback, tree, export)
		newData := []byte(header + object + "\n")
		nextFallback, _, nextExport, err := parseCache(newData)
		if err != nil || fallback != nextFallback || export != nextExport {
			t.Fatalf("generated output does not parse: %v", err)
		}
		page := wrapHTML(object, "", true)
		_, _, scripts, following := scriptParts(t, page+"<p>after</p>")
		if scripts != 1 || !following {
			t.Fatal("cached object changed the HTML boundary")
		}
	})
}

func writeTestFile(t testing.TB, path, text string) {
	t.Helper()
	must(t, os.MkdirAll(filepath.Dir(path), 0o755))
	must(t, os.WriteFile(path, []byte(text), 0o600))
}

func expectError(t *testing.T, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Fatalf("error = %v, want %v", got, want)
	}
}

func TestYAMLAndGoCatalogs(t *testing.T) {
	cfg := NewConfig(t.TempDir())
	writeTestFile(t, filepath.Join(cfg.LangDirectory, "en", "auth.yml"), "title: Hello\nvalues: [1, true, null]\n")
	writeTestFile(t, filepath.Join(cfg.LangDirectory, "en.yaml"), "Welcome: Welcome!\n")
	values := map[string]string{"Welcome": "Updated"}
	m, err := New(cfg).WithCatalog("en", values)
	must(t, err)
	values["Welcome"] = "Changed after registration"
	all, err := m.List()
	must(t, err)
	if all.JSON() != `{"en":{"auth":{"title":"Hello","values":[1,true,null]},"Welcome":"Updated"}}` {
		t.Fatalf("catalogue = %s", all.JSON())
	}
	for _, bad := range []string{"a: &a [1]\nb: *a\n", "a: 1\na: 2", "a: .inf", "a: 1\n---\nb: 2", "a: !unsafe text"} {
		_, err := parseYAML([]byte(bad))
		expectError(t, err, ErrInvalidCatalog)
	}
	_, err = m.WithCatalog("en", []byte("bytes are a scalar"))
	expectError(t, err, ErrInvalidCatalog)
	_, err = parseYAML([]byte("__proto__: {}"))
	expectError(t, err, ErrReservedKey)
}

func TestGenerationCommandError(t *testing.T) {
	m := New(NewConfig(t.TempDir()))
	var out bytes.Buffer
	expectError(t, m.RunGenerate(&out, false), ErrDirectoryNotFound)
	if out.Len() != 0 {
		t.Fatalf("failed command wrote output: %q", out.String())
	}
}
