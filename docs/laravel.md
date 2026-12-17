# Laravel for Go

Register Matice as a Laravel for Go package to install the GoBlade directive, its typed generator service and the matice:generate command.

In the application bootstrap, add `maticelaravel.Package(nil, blade.WithFS(views))` to
`framework.Options.Packages`. The adapter imports shown below use Laravel for Go v0.4.0.
`views` is the application's Blade filesystem rooted at `resources/blade`.

```go
import (
	blade "github.com/bowerbird-si/goblade/laravel"
	maticelaravel "github.com/bowerbird-si/goblade-matice/laravel"
	framework "go.laravel.com"
)

// In your options function:
options := framework.Options{
	Packages: []framework.Package{
		maticelaravel.Package(nil, blade.WithFS(views)),
	},
}
```

Pass a `*matice.Config` to override the file paths or filters. With nil, paths come from the
application base path. The adapter reads `APP_LOCALE` and `APP_FALLBACK_LOCALE`, both defaulting
to `en`, and enables the optional shared file cache in the production environment.
GoBlade’s `blade.WithLocaleResolver` can set the request locale for web and API rendering.
Retrieve the configured generator in an application context with
`framework.ServicesOf[matice.Matice](ctx)`.

If you already register Blade elsewhere, add `maticelaravel.BladeOption(generator, production)`
to that registration. The option installs the directive. Use `Package` to also register the
command and typed generator service.

Run `go run . matice:generate` from the directory of the Laravel application's main package.
See [Generated file](generated-file.md) for the default output path and flags.
