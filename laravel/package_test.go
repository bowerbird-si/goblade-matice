package laravel_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/bowerbird-si/goblade-matice"
	maticelaravel "github.com/bowerbird-si/goblade-matice/laravel"
	blade "github.com/bowerbird-si/goblade/laravel"
	framework "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

var views = fstest.MapFS{
	"page.blade.html": {Data: []byte("@translations")},
}

func TestLaravelPackageAndRequestLocale(t *testing.T) {
	cfg := prepareLang(t)
	client := laraveltest.New(t, framework.Options{
		Packages: []framework.Package{
			maticelaravel.Package(nil, blade.WithFS(views),
				blade.WithLocaleResolver(func(r *web.Request) string { return r.Header.Get("X-Locale") })),
		},
		Routes: framework.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Get("/", func(r *web.Request) *web.Response {
					ctx := matice.WithNonce(r, "request-nonce")
					return blade.View(ctx, "page", nil).ToResponse()
				})
			},
		},
	}, laraveltest.Env(map[string]string{
		"APP_BASE_PATH": cfg.OutputRoot, "APP_ENV": "production",
		"APP_LOCALE": "en", "APP_FALLBACK_LOCALE": "fr",
		"APP_URL": "http://example.com", "APP_DEBUG": "false",
	}))

	client.WithHeader("X-Locale", "fr").Get("/").AssertOK().
		AssertSee("locale: 'fr'").AssertSee("fallbackLocale: 'fr'").
		AssertSee(`nonce="request-nonce"`).AssertSee("Using cached translations")

	data, err := os.ReadFile(cfg.GenerateTranslationsPath)
	if err != nil || !strings.Contains(string(data), "locale: 'en'") {
		t.Fatalf("shared file = %q, %v", data, err)
	}
	service := framework.ServicesOf[matice.Matice](client.Context())
	assertHTML(t, service, "locale: 'en'")
}

func TestArtisanGenerate(t *testing.T) {
	cfg := prepareLang(t)
	cfg.GenerateTranslationsPath = filepath.Join(cfg.OutputRoot, "assets", "matice.js")
	client := laraveltest.New(t, framework.Options{
		Packages: []framework.Package{maticelaravel.Package(&cfg, blade.WithFS(views))},
	})
	client.Command("matice:generate --no-export").AssertSuccessful().
		AssertOutputContains("Matice translations file generated at " + cfg.GenerateTranslationsPath)
	assertExport(t, cfg.GenerateTranslationsPath, false)
	client.Command("matice:generate").AssertSuccessful()
	assertExport(t, cfg.GenerateTranslationsPath, true)
}

func TestArtisanGenerateFailures(t *testing.T) {
	t.Run("missing-lang-dir", func(t *testing.T) {
		cfg := matice.NewConfig(t.TempDir())
		client := laraveltest.New(t, framework.Options{
			Packages: []framework.Package{maticelaravel.Package(&cfg, blade.WithFS(views))},
		})
		client.Command("matice:generate").AssertFailed()
	})

	t.Run("invalid-catalog", func(t *testing.T) {
		cfg := matice.NewConfig(t.TempDir())
		if err := os.MkdirAll(cfg.LangDirectory, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(cfg.LangDirectory, "en.json"), []byte(`{broken`), 0o600); err != nil {
			t.Fatal(err)
		}
		client := laraveltest.New(t, framework.Options{
			Packages: []framework.Package{maticelaravel.Package(&cfg, blade.WithFS(views))},
		})
		client.Command("matice:generate").AssertFailed()
	})

	t.Run("outside-output-root", func(t *testing.T) {
		cfg := prepareLang(t)
		cfg.GenerateTranslationsPath = filepath.Join(t.TempDir(), "escape.js")
		client := laraveltest.New(t, framework.Options{
			Packages: []framework.Package{maticelaravel.Package(&cfg, blade.WithFS(views))},
		})
		client.Command("matice:generate").AssertFailed()
	})
}

func TestBladeOption(t *testing.T) {
	m := matice.New(prepareLang(t)).WithLocale("fr")
	client := laraveltest.New(t, framework.Options{
		Packages: []framework.Package{blade.Package(blade.WithFS(views), maticelaravel.BladeOption(m, false))},
	}, laraveltest.Env(map[string]string{"APP_DEBUG": "false"}))
	html, err := blade.Render(client.Context(), "page", nil)
	if err != nil || !strings.Contains(html, "locale: 'fr'") {
		t.Fatalf("page = %q, %v", html, err)
	}
}

func prepareLang(t *testing.T) matice.Config {
	t.Helper()
	cfg := matice.NewConfig(t.TempDir())
	if err := os.MkdirAll(cfg.LangDirectory, 0o755); err != nil {
		t.Fatal(err)
	}
	for locale, value := range map[string]string{"en": "Hello!", "fr": "Bonjour !"} {
		if err := os.WriteFile(filepath.Join(cfg.LangDirectory, locale+".json"), []byte(`{"Hello":"`+value+`"}`), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return cfg
}

func assertHTML(t *testing.T, m matice.Matice, want string) {
	t.Helper()
	html, err := m.Generate(matice.GenerateOptions{})
	if err != nil || !strings.Contains(html, want) {
		t.Fatalf("page = %q, %v, want %q", html, err, want)
	}
}

func assertExport(t *testing.T, path string, want bool) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil || strings.Contains(string(data), "export {Matice}") != want {
		t.Fatalf("generated file = %q, %v, want export = %t", data, err, want)
	}
}
