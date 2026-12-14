# Generated file

Generate one JavaScript module for your bundler or for @translations to read during production requests. The file contains the configured locale and filters.

```sh
go run . matice:generate
go run . matice:generate --no-export
```

The default target is `resources/assets/js/matice_translations.js` under the application base path.
Set `Config.GenerateTranslationsPath` for a custom path below `Config.OutputRoot`. Set both fields
when installing the generator outside the application base. Relative paths are resolved from the
process working directory. Matice creates missing parent directories and replaces a complete
file atomically. Use `--no-export` to omit the final ECMAScript export for a classic script.

With the Go API, `m.GenerateFile(true)` writes the same file with its export and returns the path.
`m.Generate(matice.GenerateOptions{JavaScript: true})` returns the object and export
as a string.

## Production reads

When the production cache is enabled, the directive generates the file on first render if it is
missing. It writes the application locale to the file and uses the request locale in the page.
The file’s data and fallback locale feed an unfiltered render. Locale selections and per-call
filters generate inline from the sources. The file remains shared across requests.

An unrelated or oversized file at the cache path is ignored and the render loads the sources.
An unreadable cache file or a symlink returns an error. Re-run the command after changing
translations, the configured fallback, or the default filters.
