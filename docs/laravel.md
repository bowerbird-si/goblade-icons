# Laravel

Register the icon registry and console commands in a Laravel for Go app and share the same configured registry with Goblade.

## Install the package

Place the result of `PackageWithBlade` in `framework.Options.Packages`:

```go
import (
	"github.com/bowerbird-si/goblade-icons"
	"github.com/bowerbird-si/goblade-icons/blade"
	iconLaravel "github.com/bowerbird-si/goblade-icons/laravel"
)

set := icons.FromStatic("demo", "demo", []icons.Entry{{Name: "dot", SVG: "<svg/>"}})
pkg := iconLaravel.PackageWithBlade([]*icons.IconSet{set}, iconLaravel.Config{
	Sets: map[string]iconLaravel.SetConfig{"demo": {Class: "size-4"}},
	Components: []blade.Option{blade.WithIconComponent("glyph")},
})
```

`PackageWithBlade` installs Goblade for the app. Pass your existing `goblade/laravel` options after the icon configuration. To install just the service and commands, use `iconLaravel.Package`. To install only the Blade extensions for a registry you already built, pass `iconLaravel.BladeOption(reg)` to `goblade/laravel.Package`.

Resolve the app registry with `iconLaravel.FromContext(ctx)`. Its context must come from the Laravel app, for example from a request, console command or `app.Context(ctx)`.

## Defaults and environment

| Field | Role |
| --- | --- |
| `Class` | Global default class, with `ICONS_CLASS` as the environment default |
| `Fallback` | Global fallback name, with `ICONS_FALLBACK` as the environment default |
| `Attributes` | Global SVG attribute bag |
| `Sets` | Overrides keyed by the set's name |
| `Components` | Blade component options for `PackageWithBlade` |

Set `HasClass` or `HasFallback` to make an empty global value explicit. Per-set `HasClass`, `HasFallback` and `HasAttributes` let you clear existing values. A bad fallback stops the app at startup.

## Console commands

Run these commands through your Laravel application binary:

| Command | Result |
| --- | --- |
| `icons:list` | Print registered static names, with dots marking subfolders |
| `icons:licenses` | Print deduplicated artwork credits and notice text |
| `icons:check demo-dot flag-flags.be` | Verify exact membership and exit with status 1 if any name is missing |

`EmbeddedSet(name, prefix, files)` adapts a trusted `fs.FS`, such as a directory compiled into the binary with `embed.FS`.
