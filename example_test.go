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

func ExampleMatice_Generate() {
	m, err := matice.New(matice.Config{}).WithCatalog("en", map[string]string{
		"Welcome": "Welcome!",
	})
	if err != nil {
		panic(err)
	}
	js, err := m.Generate(matice.GenerateOptions{JavaScript: true, NoExport: true})
	if err != nil {
		panic(err)
	}
	fmt.Print(js)
	// Output:
	// const Matice = {
	//   locale: 'en',
	//   fallbackLocale: 'en',
	//   translations: {"en":{"Welcome":"Welcome!"}}
	// }
}
