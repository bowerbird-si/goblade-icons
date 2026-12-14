package icons_test

import (
	"fmt"

	"github.com/bowerbird-si/goblade-icons"
)

func Example() {
	set := icons.FromStatic("shapes", "shape", []icons.Entry{
		{Name: "dot", SVG: `<svg viewBox="0 0 16 16"><circle cx="8" cy="8" r="4"/></svg>`},
	})
	reg, err := icons.NewBuilder().Set(set).Build()
	if err != nil {
		panic(err)
	}
	dot, err := reg.SVGWith("shape-dot", icons.NewAttributes().Size(16).Decorative())
	if err != nil {
		panic(err)
	}
	fmt.Println(dot)
	// Output:
	// <svg width="16" height="16" aria-hidden="true" viewBox="0 0 16 16"><circle cx="8" cy="8" r="4"/></svg>
}

func ExampleBuilder_Build() {
	reg, err := icons.NewBuilder().
		Class("icon").
		Set(icons.FromStatic("demo", "demo", []icons.Entry{
			{Name: "dot", SVG: `<svg viewBox="0 0 16 16"><circle cx="8" cy="8" r="2"/></svg>`},
		}).Fallback("dot")).
		Build()
	if err != nil {
		panic(err)
	}
	fmt.Println(reg.Has("demo-dot"))
	// Output:
	// true
}

func ExampleIcons_SVG() {
	reg, err := icons.NewBuilder().
		Set(icons.FromStatic("demo", "demo", []icons.Entry{
			{Name: "dot", SVG: `<svg><circle/></svg>`},
		})).
		Build()
	if err != nil {
		panic(err)
	}
	svg, err := reg.SVG("demo-dot", "w-4", icons.NewAttributes().Decorative())
	if err != nil {
		panic(err)
	}
	fmt.Println(svg.ToHTML())
	// Output:
	// <svg aria-hidden="true" class="w-4"><circle/></svg>
}
