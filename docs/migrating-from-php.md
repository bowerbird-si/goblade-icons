# Migrating from PHP

Map Blade Icons' PHP factory, configuration and template calls to the equivalent forms in goblade-icons.

## Render an icon

```php
$html = svg('shape-dot', 'size-4', ['aria-hidden' => 'true'])->toHtml();
```

```go
svg, err := reg.SVG("shape-dot", "size-4", icons.NewAttributes().Decorative())
if err != nil {
	return err
}
html := svg.ToHTML()
```

| PHP | Go |
| --- | --- |
| `svg($name)` | `reg.Icon(name)` |
| `svg($name, $attributes)` | `reg.SVGWith(name, attrs)` |
| `svg($name, $class, $attributes)` | `reg.SVG(name, class, attrs)` |
| `Factory::all()` | `reg.Sets()` |
| `$svg->width(24)` | `svg.AttrValue("width", icons.Int(24))` |
| `$svg->toHtml()` | `svg.ToHTML()` |
| `@svg(...)` and `<x-icon ... />` | The same names after [registering the Blade extensions](blade.md) |

Use builder methods for PHP's global `class`, `attributes` and `fallback` configuration. For per-set values use `IconSet.Class`, `IconSet.Attributes` and `IconSet.Fallback`, or [Laravel overrides](laravel.md#defaults-and-environment). Replace PHP attribute arrays with `Attributes` in Go or Goblade map literals in templates.

## Differences to check

- A set prefix may contain hyphens. The longest matching registered prefix wins, and prefix components use exact lookups without fallbacks.
- The builder validates fallback targets once. For an empty global fallback, use an empty string.
- Rendering inserts attributes and titles at real SVG tag boundaries. Repeated renders preserve the same title output.
- Plain titles keep PHP replacement references as literal text. Plain fluent values escape quotes and attribute names that start with `on` are rejected. Only Go code can opt in to trusted PHP interpolation.
- Remove `defer` from migrated templates and render the icon where it is used.
- Replace PHP filesystem disks and manifests with `fs.FS` or static sets. Generated artwork belongs in separate Go data packages. The PHP cache and generator commands are outside the Go API.
