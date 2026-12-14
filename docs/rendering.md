# Rendering icons

Choose a render call, merge ordered SVG attributes and give informative icons an accessible name.

| Call | Use |
| --- | --- |
| `reg.Icon(name)` | Apply configured defaults |
| `reg.SVGWith(name, attrs)` | Add attributes |
| `reg.SVG(name, class, attrs)` | Add a class and attributes |
| `reg.SVGExact(prefix, icon, class, attrs)` | Select a particular set and icon with defaults, skipping fallbacks |

Call `ToHTML()` or `String()` to render markup. `Name()` returns the resolved key without the prefix and `Contents()` returns the cleaned source.

## Ordered attributes

```go
attrs := icons.NewAttributes().
	Set("stroke-width", "1.5").
	Size(16).
	Decorative()
svg, err := reg.SVG("shape-dot", "size-4", attrs)
```

Global, set and call attributes merge in that order. Replacing a named attribute preserves its original position. Bare flags append in order. `SetBool` renders true as `"1"` and false as `""`. Use `Flag("x-cloak")` to emit a bare flag.

Classes combine in global, set and call order. A per-call named `class` attribute takes precedence over that combination. SVG attributes already present in the source are preserved verbatim, so keep attributes such as `class` out of the source when you plan to supply them at render time.

After resolving an icon, use `svg.Attr("width", "24")`, `svg.AttrValue("width", icons.Int(24))` or `svg.Flag("x-cloak")`. Each returns a new value and validates the attribute name.

## Accessibility

Use `Decorative()` next to text that already names the action. Use `Label("Home")` to add `role="img"` and `aria-label="Home"` to an informative icon. If you supply a `title` attribute, rendering adds `role="img"` and a `<title>` element to each real SVG opening. The same prepared value can be rendered repeatedly.

Plain titles escape angle brackets inside the title element. `TrustedValue` is an application opt-in to PHP's title markup and replacement behavior. See [Security](security.md) before using it.

For invalid SVG, lookup or attributes, match the sentinel with `errors.Is`. See [Troubleshooting](troubleshooting.md) for the full list.
