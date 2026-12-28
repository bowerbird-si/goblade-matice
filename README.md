# goblade-matice

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/goblade-matice/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/goblade-matice/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/goblade-matice) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/goblade-matice/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%20223%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [genl/matice](https://github.com/GENL/matice). Export Laravel-style translations to JavaScript with a GoBlade directive or the Laravel for Go command. Community package, not affiliated with Laravel.

## Quick start

```sh
go get github.com/bowerbird-si/goblade-matice
```

```go
package matice_test

import (
	"fmt"
	"strings"

	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade-matice"
)

func Example() {
	m, err := matice.New(matice.Config{}).WithCatalog("en", map[string]string{
		"Welcome": "Welcome!",
	})
	if err != nil {
		panic(err)
	}
	blade := goblade.New(matice.BladeOption(m, false))
	page, err := blade.RenderString("@translations", nil)
	if err != nil {
		panic(err)
	}
	fmt.Println(strings.Contains(page, `"Welcome":"Welcome!"`))
	// Output: true
}
```

The quick start runs in [example_test.go](example_test.go).

## PHP parity

<!-- kit:parity -->
Follows [genl/matice](https://github.com/GENL/matice) 1.3.0 (commit `e296770bb0d0`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 36 | 16 | 20 | 0 | 223 | 2026-12-14 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/goblade-matice/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- Use JSON, YAML or structured Go catalogues. Explicit JSON paths extend the lang directory. PHP group scripts leave empty entries and the translator macro becomes `m.List()`.
- Locale literals and strings are escaped for inline scripts. Prototype keys and non-finite numbers are rejected. Catalogue size, entry count and depth are bounded, and symlinks below configured roots are refused.
- A qualified namespace walks the named locale and group. Filters cap the depth of a path they can create.
- The production cache is created on first render with the application locale. Rendering uses the request locale and bypasses the shared file for explicit selections. Cache contents are parsed and re-encoded as data, and export markers within messages are preserved.
- The file header names the Go command. Writes are atomic and confined to the configured output root.
- Register the package and its typed config in Go. Access the generator directly or through Laravel for Go's typed services. Go returns typed errors in place of PHP exceptions and HTTP aborts.
- Import the upstream JavaScript helper through your bundler. The Go package supplies its Matice object.

See [Migrating from PHP](docs/migrating-from-php.md) for the API mapping.

## Installation and configuration

See the [guide](https://github.com/bowerbird-si/goblade-matice/blob/main/docs/index.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/goblade-matice` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
16 tests · 223 PHP fixtures · 2 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [genl/matice](https://github.com/GENL/matice). Its licence notice is in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->
