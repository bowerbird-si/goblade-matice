# Translation files

Put whole-locale files at the root of your lang directory and group files under a locale folder. The generator combines both layouts.

```text
lang/
├── en.json
├── en/
│   ├── auth.json
│   └── admin/
│       └── dashboard.yaml
└── fr/
    └── auth.json
```

`lang/en/auth.json` holds the group `auth`:

```json
{"failed":"These credentials do not match."}
```

`lang/en.json` holds messages keyed by their source text:

```json
{"Welcome, :name":"Welcome, :name!"}
```

A JSON or YAML catalogue starts with an object or array and can contain strings, numbers, booleans,
null, nested objects and arrays. YAML accepts JSON-compatible values. Aliases, custom tags, multiple
documents and duplicate YAML keys fail validation. JSON uses PHP’s associative array rules.
String keys overwrite in place, numeric keys are renumbered during merges, and an empty collection
is serialized as `[]`. Group entries are visited in filename order.

The loader merges locale-level files into their locale after reading groups. It then visits
`Config.JSONPaths` in order, loading locale files at each root. Missing additional roots are
skipped. A missing primary lang root returns `ErrDirectoryNotFound`. `WithCatalog` accepts
JSON-marshalable Go values and merges them after the files. Use `Config{}` for a generator with
only in-memory catalogues. Explicit locale selections use name lookup in the loaded tree.

Convert PHP group files to group JSON during migration. Entries with an unrecognized extension
can leave an empty group or reset an earlier group of the same stem, according to PHP’s folder
iteration rules.
