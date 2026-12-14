package matice

import (
	"context"
	"fmt"
	"reflect"
	"strconv"

	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade/translate"
)

type nonceKey struct{}

// WithNonce supplies the CSP nonce for PHP's @translations via the render
// context. Pass goblade.WithContext(WithNonce(ctx, nonce)) to Render.
func WithNonce(ctx context.Context, nonce string) context.Context {
	return context.WithValue(ctx, nonceKey{}, nonce)
}

// BladeOption registers PHP's @translations. Pass BladeOption(m, false) to
// goblade.New; pass true in production to enable the configured file cache.
func BladeOption(m Matice, production bool) goblade.Option {
	return goblade.WithDirectiveFunc("translations", func(ctx *goblade.DirectiveContext) (goblade.HTML, error) {
		opts, err := directiveOptions(ctx)
		if err != nil {
			return goblade.HTML{}, err
		}
		if opts.Nonce == "" {
			opts.Nonce, _ = ctx.Context.Value(nonceKey{}).(string)
		}
		opts.UseCache = production && m.config.UseGeneratedTranslationsFileInProd
		if opts.UseCache {
			m.ensureFile()
		}
		request := m
		if locale := translate.LocaleFromContext(ctx.Context); locale != "" {
			request = m.WithLocale(locale)
		}
		html, err := request.GenerateFromBlade(opts)
		if err != nil {
			return goblade.HTML{}, err
		}
		return goblade.TrustedHTML(html), nil
	})
}

func directiveOptions(ctx *goblade.DirectiveContext) (GenerateOptions, error) {
	var opts GenerateOptions
	if len(ctx.Args) > 5 {
		return opts, fmt.Errorf("%w: expected locales, options and named filters or nonce", ErrInvalidArgument)
	}
	for i, arg := range ctx.Args {
		switch {
		case arg.Label != "":
			if err := setOption(&opts, arg.Label, arg.Value, true); err != nil {
				return opts, err
			}
		case i == 0:
			locales, err := directiveLocales(arg.Value)
			if err != nil {
				return opts, err
			}
			opts.Locales = locales
		case i == 1:
			if err := directiveMap(ctx, i, &opts); err != nil {
				return opts, err
			}
		default:
			return opts, fmt.Errorf("%w: extra positional argument", ErrInvalidArgument)
		}
	}
	return opts, nil
}

func directiveLocales(value any) ([]string, error) {
	if value == nil {
		return nil, nil
	}
	if text, ok := value.(string); ok {
		return ParseLocales(text), nil
	}
	if values, ok := directiveList(value); ok {
		return values, nil
	}
	return nil, fmt.Errorf("%w: locales must be a string or list of names", ErrInvalidArgument)
}

func directiveMap(ctx *goblade.DirectiveContext, i int, opts *GenerateOptions) error {
	value := ctx.Args[i].Value
	if value == nil {
		return nil
	}
	if _, ok := value.(interface{ GobladeObject() }); ok {
		entries, err := ctx.Entries(i)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			key, _ := entry.Key.(string)
			if err := setOption(opts, key, entry.Value, false); err != nil {
				return err
			}
		}
		return nil
	}
	v := reflect.ValueOf(value)
	if v.Kind() == reflect.Map && v.Type().Key().Kind() == reflect.String {
		if v.Len() > 256 {
			return ErrInvalidArgument
		}
		it := v.MapRange()
		for it.Next() {
			if err := setOption(opts, it.Key().String(), it.Value().Interface(), false); err != nil {
				return err
			}
		}
		return nil
	}
	if (v.Kind() == reflect.Slice || v.Kind() == reflect.Array) && v.Len() == 0 {
		return nil
	}
	return fmt.Errorf("%w: second argument must be an options map", ErrInvalidArgument)
}

func setOption(opts *GenerateOptions, key string, value any, strict bool) error {
	switch key {
	case "only", "except":
		dest := &opts.Restrictions.Only
		if key == "except" {
			dest = &opts.Restrictions.Except
		}
		if *dest != nil {
			return fmt.Errorf("%w: duplicate %s", ErrInvalidArgument, key)
		}
		switch arg := value.(type) {
		case nil:
			*dest = []string{}
		case bool:
			if arg {
				*dest = []string{"1"}
			} else {
				*dest = []string{}
			}
		default:
			if items, ok := directiveList(value); ok {
				*dest = items
			} else if name, ok := directiveName(value); ok {
				*dest = []string{name}
			} else {
				return fmt.Errorf("%w: %s must be a namespace or list", ErrInvalidArgument, key)
			}
		}
	case "nonce":
		nonce, ok := value.(string)
		if !ok {
			return fmt.Errorf("%w: nonce must be a string", ErrInvalidArgument)
		}
		opts.Nonce = nonce
	default:
		if strict {
			return fmt.Errorf("%w: unknown argument %q", ErrInvalidArgument, key)
		}
		opts.Restrictions.other = true
	}
	return nil
}

func directiveList(value any) ([]string, bool) {
	v := reflect.ValueOf(value)
	if (v.Kind() != reflect.Slice && v.Kind() != reflect.Array) || v.Len() > 256 {
		return nil, false
	}
	out := make([]string, v.Len())
	for i := range out {
		name, ok := directiveName(v.Index(i).Interface())
		if !ok {
			return nil, false
		}
		out[i] = name
	}
	return out, true
}

func directiveName(value any) (string, bool) {
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.String:
		return v.String(), true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(v.Uint(), 10), true
	default:
		return "", false
	}
}
