# Filtering

Apply only and except globally or in one view to choose which namespaces reach the browser. The exclusion runs after the inclusion.

Use a short name such as `auth` across the selected locales, a qualified path such as `fr/auth`
for one locale, or a locale name to select that locale’s root. A file extension is optional.
Nested folder and key paths can use slash separators, as in `en/admin/dashboard/stats/users`.

```blade
@translations(['en', 'fr'], only: ['auth'], except: ['fr/auth/throttle'])
```

Set `Config.Only` and `Config.Except` for the defaults. In Go, a nil slice in `Restrictions`
inherits the relevant default and an empty slice clears it. An empty array also clears the
default in a template. A scalar namespace stands for a list of one. A `null` option clears
the relevant default.

A missing path under an existing locale can appear as `null` in an `only` result. An explicit
locale missing after the filters run causes `ErrLocaleNotFound`. An explicit locale selection or
a per-call filter bypasses the shared production cache.
