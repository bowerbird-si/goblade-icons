# Blade templates

Use goblade-icons as a helper, directive or component in a Goblade environment with your configured registry.

```go
import (
	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade-icons/blade"
)

// With reg built at startup:
env := goblade.NewEnvironment(blade.Extensions(reg)...)
```

## Four entry points

```blade
{{ svg('demo-dot', 'size-4') }}
@svg('demo-dot', {'title': 'Status', 'aria-hidden': 'false'})
<x-icon name="demo-dot" class="size-4" />
<x-demo-dot class="size-4" x-cloak />
```

The helper and directive accept a name alone, a name and a class, a name and a map, or all three. Map literals use template order. Go maps use sorted keys. A numeric key such as `'0'` turns its value into a bare flag.

The generic component consumes `name`. Component `class` values join the global and set defaults. Prefix components use an exact lookup, so a typo returns a render error even when the set has a fallback. Bound attributes accept strings, booleans and numbers. Goblade HTML and stringable values follow plain-text SVG rules.

## Choose component tags

Pass `blade.WithIconComponent("glyph")` to render `<x-glyph name="demo-dot" />`. Use `blade.WithoutIconComponent()` to omit the generic tag, or `blade.WithSetComponents(false)` to omit all prefix components. The helper and directive remain available with either option.
