# Cookbook

Render an accessible button, embed brand artwork with subfolders, and verify that stored icon names resolve before deploying.

## Add an icon-only button

With the `demo` set registered in Goblade, pass `iconName: "demo-dot"` in the view data:

```blade
<button aria-label="Save"><x-icon :name="iconName" aria-hidden="true" focusable="false" class="size-4" /></button>
```

The button's label provides the accessible name. An icon next to visible button text can use the same SVG attributes.

## Embed a directory of brand SVGs

Put an application-owned SVG in `svg/flags/be.svg` and embed the directory:

```go
import (
	"embed"
	"io/fs"

	"github.com/bowerbird-si/goblade-icons"
)

//go:embed svg
var artwork embed.FS

func brandRegistry() (*icons.Icons, error) {
	files, err := fs.Sub(artwork, "svg")
	if err != nil {
		return nil, err
	}
	return icons.NewBuilder().Set(icons.FromFS("brand", "brand", files)).Build()
}
```

Render it with `reg.Icon("brand-flags.be")`. If you want a list of the assets in the registry, create an enumerable static set instead.

## Verify configured icons in CI

Install the Laravel package with the same icon sets your application uses. Run the application binary and give `icons:check` the names you store in configuration:

```sh
./artisan icons:check demo-dot brand-flags.be
```

Each missing name produces a line and causes exit status 1 even if the registry could render a fallback. For a database-backed name during a request, pass a plain string to `svg()` and use a validated set or global fallback for the display.
