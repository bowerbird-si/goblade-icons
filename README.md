# goblade-icons

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/goblade-icons/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/goblade-icons/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/goblade-icons) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/goblade-icons/) [![PHP parity: core](https://img.shields.io/badge/parity-core%20%C2%B7%2014%20fixtures-green?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of `blade-ui-kit/blade-icons`. Render inline SVG icons in Go and Goblade with Blade Icons' class and attribute merge rules.
Register your own SVGs or separate data packages, then reuse the registry to render icons in Go, Blade templates, or Laravel for Go.

## Quick start

```sh
go get github.com/bowerbird-si/goblade-icons
```

```go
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
```

Run the example with `go test -run Example .`. See [Getting started](docs/getting-started.md) for a runnable program.

## PHP parity

<!-- kit:parity -->
Follows [blade-ui-kit/blade-icons](https://github.com/driesvints/blade-icons) 1.11.0 (commit `9a6e9f0cd96f`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| core | 13 | 5 | 5 | 3 | 14 | 2026-12-14 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/goblade-icons/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- The renderer validates icon names and fallback targets. The longest matching prefix wins, and prefix components use exact lookups.
- Insertion follows SVG tag boundaries. Plain titles escape angle brackets, plain fluent values escape quotes, and attribute names beginning with `on` are rejected.
- The same SVG value renders identically on every call. Deferred stack output is unsupported.
- Use Go filesystem sources for application SVGs and the static set interface for generated data. The PHP cache, disk configuration and generator commands are outside this release.

## Installation and configuration

| Import | Adds |
| --- | --- |
| `github.com/bowerbird-si/goblade-icons` | Standard-library renderer and icon sets |
| `github.com/bowerbird-si/goblade-icons/blade` | Helper, directive and components for Goblade 0.10 |
| `github.com/bowerbird-si/goblade-icons/laravel` | Registry service, console commands and Blade configuration for Laravel for Go 0.7 |

The [guide](docs/index.md) covers defaults, icon sources, templates, Laravel setup and the PHP migration.

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/goblade-icons` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
34 tests · 14 PHP fixtures · 2 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`oxblade-icons`](https://github.com/bowerbird-si/oxblade-icons) ([docs](https://oss.bowerbird.si/oxblade-icons/)): the Rust version of this package.
- [`goblade`](https://github.com/bowerbird-si/goblade) ([docs](https://oss.bowerbird.si/goblade/)): blade template engine that hosts the icon extensions.
<!-- /kit:related -->

## Contributing

Issues and pull requests of any size are welcome, including AI-assisted contributions. Please say what you checked. Run `scripts/kit ci` before opening a pull request. See [CONTRIBUTING.md](CONTRIBUTING.md).

## Credits

Based on [blade-ui-kit/blade-icons](https://github.com/driesvints/blade-icons). See [NOTICE](NOTICE) for the upstream licence. The conformance suite uses PHP-rendered digests for [Blade Heroicons](https://github.com/driesvints/blade-heroicons) and [Blade Lucide Icons](https://github.com/mallardduck/blade-lucide-icons).

## Status and licence

Alpha. Maintenance is active. Community package, not affiliated with Laravel.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->
