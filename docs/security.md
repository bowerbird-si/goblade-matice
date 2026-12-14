# Security

Matice treats catalogue text and cached translation files as data. Keep the configured roots and the template source under application control.

- Place `@translations` in ordinary HTML. Avoid attributes, existing script elements, raw-text
  elements such as `textarea`, and plain-text views.
- For CSP, issue a fresh nonce per response and pass it in the GoBlade render context with
  `matice.WithNonce`. Matice escapes the nonce when writing the attribute.
- Keep secrets out of translation files. The generator writes messages to the browser. Filters
  control which groups are exported.
- Keep translations as text when you use them in the browser. If you also use them as HTML in
  another context, that context needs its own escaping or sanitization.

## Limits

Each load accepts up to 32 MiB of catalogue data across the configured roots and registered Go
catalogues, and visits up to 200,000 filesystem entries. Folders allow 64 levels below a locale.
A source document allows up to 128 collection levels. An `only` path may build at most 64
segments. The cache reader accepts up to 192 MiB and validates the generated object layout.

See the [threat model](../THREAT_MODEL.md) for the controls and their evidence. Report issues
through the [security policy](../SECURITY.md).
