# Changelog

All notable changes follow [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [0.1.1] - 2026-12-14

### Fixed

- Create the `trailing.dot.` conformance fixture at test time instead of committing a path element ending in `.`, which Go module zips reject (`v0.1.0` is retracted in `go.mod`).
- Add `TestModuleZipFilePaths` to verify all committed paths satisfy Go module zip path rules.

## [0.1.0] - 2026-12-14

### Added

- Load JSON, YAML and Go translation catalogues with locale and namespace selection.
- Render Matice JavaScript and nonce-bearing `@translations` scripts in GoBlade.
- Generate translation modules atomically and reuse validated files in production.
- Register `matice:generate` and its `--no-export` flag in Laravel for Go.
- Replay 223 fixtures from genl/matice 1.3.0.
