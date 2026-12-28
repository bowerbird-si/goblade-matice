# Getting started

Install goblade-matice and render a GoBlade view containing one English translation. Use Go 1.27 or later and GoBlade v0.10.

```sh
go get github.com/bowerbird-si/goblade-matice
```

Save this as `main.go` and run `go run .`.

```go
package main

import (
	"fmt"
	"strings"

	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade-matice"
)

func main() {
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
}
```

This prints `true`. For an application with a `lang` directory, start with
`matice.New(matice.NewConfig("."))`. The loader finds the translations on each render in development.

To register the directive in a framework application, use the [Laravel for Go adapter](laravel.md).
See [JavaScript](javascript.md) to use the generated object.
