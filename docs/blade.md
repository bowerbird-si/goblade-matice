# GoBlade directive

Place @translations once in a layout to render a script with the active locale, fallback locale and selected translation groups.

Register `matice.BladeOption(m, false)` on your GoBlade engine. In production, pass `true` to
enable the file cache when configured. Place the directive in ordinary HTML before any
application script that uses Matice.

```blade
@translations
@translations()
@translations(null)
@translations('en, fr')
@translations(['en', 'fr'])
@translations('fr', { only: ['auth'], except: 'passwords' })
@translations('fr', only: ['auth'])
@translations(locale, options)
```

Choose one of these forms for a page. An omitted or empty locale selection loads every locale.
An explicit selection adds the configured fallback. The locale written to `Matice.locale` comes
from the generator or the request context, even when the directive selects a different set of
available translations. Set the request locale with `translate.WithLocale` from GoBlade’s
`translate` package and render with `goblade.WithContext(ctx)`.

Use `@translations(nonce: requestNonce)` for a nonce from view data or pass the
request context through `matice.WithNonce(ctx, nonce)` before rendering. The nonce is escaped
for a quoted attribute. You still set the matching Content Security Policy on the response.

See [Filtering](filtering.md) for per-call overrides and the [generated file](generated-file.md)
for production cache rules.
