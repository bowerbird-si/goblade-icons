# Icon sets

A registry resolves icon names against the sets you register at startup and applies each set's defaults and fallback.

## Choose a source

| Constructor | Use |
| --- | --- |
| `FromStatic(name, prefix, entries)` | An enumerable table of trusted SVG strings |
| `FromPackage(set)` | Generated Go data that implements `StaticSet` |
| `FromLookup(name, prefix, fn)` | A callback that can resolve a slash-separated key |
| `FromFS(name, prefix, files)` | Lookup of `<key>.svg` in an application-owned `fs.FS` |

A generated data package supplies `IconSetMeta()` and `IconSetEntries()`. Format 1 carries a name, prefix, upstream source, SPDX identifier, notice text, and a table of key and SVG pairs. Handle the error from `FromPackage` if you load data whose format may vary. `MustFromPackage` is suitable for a known set checked at startup.

`Keys` and `Names(prefix)` enumerate static entries in sorted key order. Callbacks and filesystem sets support lookups only. Callbacks must support concurrent reads when the registry is shared.

## Resolve names

Set and prefix identifiers use ASCII letters, digits, underscores and hyphens. The longest prefix followed by a hyphen selects the set. For example, `brand-line-dot` resolves as `dot` in `brand-line` if both `brand` and `brand-line` are registered. If no such match exists, a name equal to a registered prefix is tried as a key in that set, followed by the default set lookup when no prefix matches at all.

A set named `default` handles names without a matching prefix. Use an empty prefix to expose a set through unprefixed default names. Names with subfolders use dots when rendering. A render of `brand-flags.be` reads `flags/be.svg` from the `brand` filesystem set. Lookup names must have nonempty ASCII segments.

## Configure defaults

Use `Class` and `Attributes` on the builder for global defaults and on each set for set defaults. The set methods return a copy so the same source can be configured differently in two registries.

Use `set.Fallback("flags.be")` for a fallback key within that set. Use `builder.Fallback("brand-flags.be")` for a global fallback name. `Build` checks both targets directly. An empty string clears a fallback, and PHP's global value `"0"` also disables it.

Ordinary renders try the requested key, the selected set's fallback, then the global fallback with its own set defaults. `Has` and `SVGExact` report exact membership.

## Track artwork licenses

Record upstream provenance with `Source` and attach artwork notices with `Notice`. `Icons.Notices()` deduplicates matching title, SPDX and text triples in registration order. Include the artwork notices when distributing the SVGs.
