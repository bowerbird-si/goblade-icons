# Troubleshooting

Find the cause of a bad icon name, failed fallback, rejected SVG or unexpected class in rendered output.

| Sentinel | Cause | Action |
| --- | --- | --- |
| `ErrNotFound` | No matching icon or fallback | Check the set prefix and key. Prefix components require exact membership. |
| `ErrInvalidName` | The set or key contains invalid characters or empty segments | Use ASCII letters, digits, hyphens and underscores. Use dots for subfolders in render names. |
| `ErrInvalidAttribute` | An attribute name is invalid or begins with `on` | Use a validated name and bind behavior outside the SVG attribute. |
| `ErrInvalidSVG` | The source is outside the inline SVG subset | Check for balanced tags, quoted attributes, a single SVG root and passive elements. |
| `ErrDuplicateSet` | A set name or prefix is already registered | Choose unique set names and prefixes. |
| `ErrUnknownFallback` | The configured fallback does not resolve exactly | Use a local key for a set fallback or a render name for a global fallback. |
| `ErrDeferred` | A render requests deferred stack output | Remove the attribute or supply boolean false. |

Match errors with `errors.Is(err, icons.ErrNotFound)` or the appropriate sentinel.

If `icons:list` omits an icon you can render, check the source. It lists static sets only. If global classes disappear, check for a per-call `class` attribute. Duplicate source and injected attributes can occur when the SVG file already supplies the same name.

If a Laravel override has no effect, key `Config.Sets` by set name rather than prefix. Explicit empty overrides require the relevant `Has` field. If Blade cannot find the icon helpers, install `blade.Extensions(reg)` for that environment or use [the Laravel integration](laravel.md#install-the-package).
