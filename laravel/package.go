// Package laravel installs the PHP MaticeServiceProvider equivalent in
// Laravel for Go.
package laravel

import (
	"context"
	"flag"
	"slices"

	"github.com/bowerbird-si/goblade-matice"
	blade "github.com/bowerbird-si/goblade/laravel"
	framework "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
)

// BladeOption attaches PHP's @translations to an existing Blade package.
// For example, use blade.Package(BladeOption(m, true)) for production.
func BladeOption(m matice.Matice, production bool) blade.Option {
	return blade.WithExtensions(matice.BladeOption(m, production))
}

// Package installs Blade and the PHP provider's matice:generate command.
// Pass Package(nil, blade.WithFS(views)) for application defaults.
func Package(cfg *matice.Config, opts ...blade.Option) framework.Package {
	p := registration{opts: slices.Clone(opts)}
	if cfg != nil {
		copied := *cfg
		copied.JSONPaths = slices.Clone(cfg.JSONPaths)
		copied.Only = slices.Clone(cfg.Only)
		copied.Except = slices.Clone(cfg.Except)
		p.cfg = &copied
	}
	return p
}

type registration struct {
	cfg  *matice.Config
	opts []blade.Option
}

func (p registration) Register(app *framework.Registrar) error {
	cfg := matice.NewConfig(app.Config().App.BasePath)
	if p.cfg != nil {
		cfg = *p.cfg
	}
	locale := app.Env().String("APP_LOCALE", "en")
	fallback := app.Env().String("APP_FALLBACK_LOCALE", "en")
	m := matice.New(cfg).WithLocale(locale).WithFallbackLocale(fallback)
	production := app.Config().App.Env == config.Production
	opts := append([]blade.Option{blade.WithLocale(locale)}, p.opts...)
	opts = append(opts, BladeOption(m, production))
	app.Services(m)
	app.Commands(&generateCommand{matice: m})
	return blade.Package(opts...).Register(app)
}

type generateCommand struct {
	matice   matice.Matice
	noExport bool
}

func (*generateCommand) Name() string        { return "matice:generate" }
func (*generateCommand) Description() string { return "Generate the Matice translation file" }

func (c *generateCommand) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&c.noExport, "no-export", false, "omit the ECMAScript export")
}

func (c *generateCommand) Run(ctx context.Context, out *console.Console) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return c.matice.RunGenerate(out.Stdout(), c.noExport)
}
