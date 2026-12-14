# Migrating from PHP

Replace genl/matice 1.3.0’s service provider with a Go registration and its PHP group files with JSON or YAML. The JavaScript helper can stay in your frontend.

| PHP | Go |
| --- | --- |
| `@translations(['fr'], ['only' => ['auth']])` | `@translations(['fr'], { only: ['auth'] })` |
| `Matice::generate(...)` | `m.Generate(matice.GenerateOptions{...})` |
| `Matice::generateFromBlade(...)` | `m.GenerateFromBlade(opts)` |
| `Matice::translations(...)` | `m.Translations(locales, restrictions)` |
| `Lang::list()` and `makeFolderFilesTree()` | `m.List()` |
| `Lang::addJsonPath(...)` | `Config.JSONPaths` |
| `php artisan matice:generate` | `go run . matice:generate` |
| `config('matice.lang_directory')` | `Config.LangDirectory` |
| `config('matice.generate_translations_path')` | `Config.GenerateTranslationsPath` within `Config.OutputRoot` |
| `config('matice.use_generated_translations_file_in_prod')` | `Config.UseGeneratedTranslationsFileInProd` |
| `config('matice.only')` and `config('matice.except')` | `Config.Only` and `Config.Except` |

## Differences you may see

- Register the adapter in the application's package list. Use typed config in Go and obtain
  the generator as an application service or from `matice.New`. The Composer alias, config
  publishing and PHP translator macro have Go equivalents in those calls.
- Convert each PHP group to JSON or YAML, or supply Go values through `WithCatalog`.
  Extra locale-file roots are explicit configuration.
- The script escapes locale literals and translation strings that could affect HTML parsing.
  Reserved prototype keys, non-finite numbers, excessive nesting and symbolic links below
  the configured roots are rejected. The loader also caps files and directory entries.
- Filters with a slash walk the locale and group path separately. With an `en.admin` locale
  and an `en/admin` group, selecting `en/admin` addresses the group.
- The shared generated file is created on first production render and records the application
  locale. The render uses the current request locale. Requests that select locales or groups
  read the source catalogues.
- Cache reads parse the file and re-encode its data. Invalid or oversized cache files fall
  back to inline generation. The trailing export is stripped from HTML while translation text
  containing `export {Matice}` is preserved.
- Generated comments name the Go command, and output goes through an atomic replace below the
  configured root. Go errors support `errors.Is`; the PHP cache-without-HTML HTTP abort becomes
  `ErrCacheWithoutHTML`.
- Import the upstream npm package in your bundler. This module supplies its data and the Go
  integration.

See the [parity matrix](../parity.toml) for all tracked abilities.
