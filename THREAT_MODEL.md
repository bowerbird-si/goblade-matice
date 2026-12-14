# Translation script and file threat model

The generator reads translation data and places it in HTML or a JavaScript file.
The protected assets are the response's script boundary, the configured output file, and
files outside the configured translation and output directories.

## Trust boundaries

Application code, template source and the configured root paths are trusted. Catalogue
text, entry names, cache contents, request locale and request nonce are treated as data.
An operator may configure a symlink as a root. Symbolic links encountered while reading
visible entries below a root, or checking the cache/output path, are rejected.

| Threat | Control and evidence |
| --- | --- |
| A translation closes the element or puts its tokenizer into a different script state | Encode slashes and potential script/comment openers in translation keys and values. Escape the quote, backslash, controls, line separators and every less-than character in each locale literal. An HTML parser verifies the element and following markup in `TestScriptBoundaries` and `FuzzCatalogScript`. |
| A nonce adds an HTML attribute | Escape quotes, ampersands and angle brackets in a quoted attribute. `TestScriptBoundaries` verifies the attribute round trip. |
| A key alters the JavaScript object prototype | Reject `__proto__` in catalogue data, names and inclusion paths. The PHP fixtures exercise each source. |
| Unbounded catalogue input or special files | Bound combined input, entry count and nesting, and read regular files. Reject non-finite numbers, invalid UTF-8 and unpaired JSON surrogates. YAML aliases and custom tags are rejected. |
| File reads or writes escape their configured roots | Open paths through `os.Root`. Locale names select entries in memory. Refuse traversal and links on the generated path. `TestPathConfinement` covers an outside file, an outside directory and explicit parent traversal. |
| An altered cache supplies arbitrary script | Accept the generated object layout, discard comments, parse only literal strings and JSON, and re-encode all fields. `TestCacheValidation` and `FuzzGeneratedFile` exercise this path. |
| Concurrent requests see part of a write or change the shared locale | Generate a distinct temporary file in the same directory, synchronize and close it, then rename it. Requests encode their own locale independently. `TestConcurrentGeneration` checks concurrent use. |

Configuration must point to application-managed directories. A deployment that allows other
processes to move directories, create device files, add hard links or change mounts needs OS
permissions and isolation for those processes. The package does not validate the placement of
a directive in a template or sanitize later uses of translated values as HTML. The upstream
JavaScript helper is outside this package's trust boundary.
