# Getting started

Install goblade-icons, register one SVG and render a decorative icon from an ordinary Go program.

You need Go 1.27 or later. In your Go module, run:

```sh
go get github.com/bowerbird-si/goblade-icons
```

Save this as `main.go`:

```go
package main

import (
	"fmt"

	"github.com/bowerbird-si/goblade-icons"
)

func main() {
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
}
```

Run it with `go run .`:

```html
<svg width="16" height="16" aria-hidden="true" viewBox="0 0 16 16"><circle cx="8" cy="8" r="4"/></svg>
```

Build the registry during startup and share it across renders. With Goblade, pass `blade.Extensions(reg)...` to `goblade.NewEnvironment`. To install the commands and the same registry in Laravel, use `laravel.PackageWithBlade` in your app's package list.

Continue with [Icon sets](icon-sets.md), [Blade templates](blade.md), or [Laravel](laravel.md).
