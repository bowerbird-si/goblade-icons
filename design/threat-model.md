# SVG rendering threat model

The renderer takes application-owned SVG and returns markup for an HTML response. Static tables, packaged assets, filesystems and callbacks are inside the application's trust boundary. The parser limits markup interpolation to balanced SVG elements. Source attributes and URLs are trusted as supplied. Keep user uploads and user-controlled directories outside the registry.

## Lookup and configuration

Request data can provide a name. The renderer validates the full name and any suffix left after prefix resolution before calling the source. Each nonempty ASCII segment can contain letters, digits, underscores and hyphens. Dots become slashes. Callbacks and filesystems receive only validated relative keys. Prefix components skip fallbacks. Startup checks that fallbacks resolve directly, which prevents fallback recursion.

## Markup and attribute trust

- SVG sources use one `svg` root and a passive element allowlist. Insertion skips quoted source attributes, comments and CDATA. The parser rejects malformed declarations, HTML integration points, markup inside `title` and `desc`, and trailing non-whitespace.
- Attribute keys are supplied by the application or template authors. They must use the SVG name subset and cannot start with `on`, regardless of case. The application still controls the values allowed in CSS and URL attributes.
- Plain strings encode double quotes within attribute values and angle brackets within the title element. `$0`, `\0` and `${0}` remain literal for these values. Goblade HTML, stringable and escapable values all follow this path.
- `TrustedValue` is a Go-only opt-in for application-owned title markup and PHP replacement expansion. A fluent `AttrValue` call with a trusted value also retains quotes verbatim. Initial attribute bags encode quotes for plain and trusted values alike.

## Verification

The PHP fixture replay covers exact attribute merge order and trusted replacement behavior. Tests cover invalid SVG boundaries, event-handler names, repeated rendering and text conversion across all four template forms.

`FuzzLookupAndRender` varies the name, class, attribute key and value, title and SVG source. `FuzzBladeRender` exercises the helper, directive and components with plain and HTML-marked strings. Both verify literal, escaped plain-title output.
