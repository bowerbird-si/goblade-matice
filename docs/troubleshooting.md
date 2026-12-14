# Troubleshooting

Find the file, locale or filter behind a missing translation. Match Go errors with errors.Is when you need to handle a failure in application code.

| Symptom | Cause and fix |
| --- | --- |
| `ErrDirectoryNotFound` | Check that the configured lang directory exists and is a directory. |
| `ErrLocaleNotFound` | Check the exact locale name, fallback and filters. A filter may remove the requested locale. |
| `ErrInvalidCatalog` | Check the encoding, file format, root type, number range and depth. JSON or YAML starts with an object or array. |
| `ErrReservedKey` | Rename the `__proto__` key, group or selected namespace. |
| `ErrInputTooLarge`, `ErrTooManyEntries`, or `ErrDepth` | Reduce the catalogue size or simplify the file and namespace hierarchy. |
| `ErrCacheWithoutHTML` | Turn off `UseCache` when requesting standalone JavaScript. |
| `ErrSymlink`, `ErrRead`, or `ErrWrite` | Check paths, permissions and the types of files below the configured roots. |
| `ErrInvalidArgument` | Use a locale string or list and a map for the second argument. Check the directive syntax or argument types. |
| Stale messages after deployment | Run `matice:generate` after updating sources or default filters. |
| `Matice` is undefined | Load the translation script before the helper, or expose the generated module as described in [JavaScript](javascript.md). |
| The browser blocks the script | Use a nonce from the same CSP policy as the page and pass it to the directive. |
