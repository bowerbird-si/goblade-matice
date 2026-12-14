# Conformance inputs

The immutable PHP answers are in `conformance/`, synced from oxblade-matice at the commit in
`parity.toml`. `cases/` and `lang/` contain the same commit's input cases and translation files.
The test harness creates the two symlinks in the symlink tree and the `trailing.dot.` file in the
quirks tree because Go module archives omit symlinks and reject path elements ending in `.`. It
converts `.php.json` files to equivalent group JSON for migrated cases and creates inert PHP paths
for the literal PHP cases.

`go-differences.json` records both complete outcomes for every mismatch between PHP and Go,
including Go error diagnostics and the native command name in generated headers. Tests compare
the untouched PHP answer against the PHP pin and compare the actual Go answer against the Go pin.
