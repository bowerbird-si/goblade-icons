# Security

Keep SVG sources under application control and use plain text for request-controlled icon names, classes, labels and comparable attributes.

## Trust boundary

Static and generated SVG tables, embedded directories, runtime filesystems and callbacks are trusted sources. Treat their asset supply chain as part of the application. SVG validation checks markup structure before interpolation. It does not sanitize artwork, source attributes, URI schemes or CSS.

The renderer rejects unsafe lookup path segments, malformed SVG, event-handler attribute names and markup inside `title` or `desc`. Plain values keep quotes encoded within attribute values and angle brackets encoded within titles. Plain titles keep replacement references such as `$0` and `\0` literal. Goblade's HTML, stringable and escapable markers also use plain SVG interpolation.

## Application policy

- Keep uploaded artwork outside the inline registry.
- Choose attribute keys in the application or its templates. For CSS and URL attributes, validate values against the policy for that context.
- Reserve `TrustedValue` and `SetTrusted` for application-owned values. Trusted fluent attributes may include verbatim quotes, and trusted titles can introduce markup and expand PHP backreferences.

See the [threat model](../design/threat-model.md) for the parser and trust levels. Report vulnerabilities through the private process in the [security policy](../SECURITY.md).
