# Cookbook

Export selected groups for a localized page, or build one module as a deployment step using the Laravel for Go command.

## One page with a request nonce

Set the locale and CSP nonce on the render context. The nonce must match the one in your
response policy.

```go
ctx = translate.WithLocale(ctx, "fr")
ctx = matice.WithNonce(ctx, nonce)
page, err := engine.RenderString(
	`@translations('fr', only: ['auth'])`,
	nil, goblade.WithContext(ctx),
)
```

Here `translate` is `github.com/bowerbird-si/goblade/translate`. Register the engine as in
[Getting started](getting-started.md). Supply the `auth` group in both French and the configured
fallback locale. The request keeps `Matice.locale` as `fr`. Only the selected locale data and
the fallback’s group are exported.

## Build a module for a bundler

Register the [Laravel adapter](laravel.md), put the message in `lang/en/auth.json`, then run
`go run . matice:generate` before your frontend build. Import the file using the
[generated module example](javascript.md). Regenerate it when translations change.
For an output path inside your frontend sources, set `GenerateTranslationsPath` when you build
the app options.
