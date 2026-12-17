# Changelog

All notable changes follow [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [0.2.0] - 2026-12-17

### Changed

- **Breaking:** Upgraded minimum dependencies to `go.laravel.com v0.4.0` and `github.com/bowerbird-si/goblade v0.9.0`.
- Updated the package kit pin to `kit-v0.3.29`.

### Migration

- **Upgrading from `v0.1.x`:** Upgrade your application to `go.laravel.com v0.4.0` and `github.com/bowerbird-si/goblade v0.9.0` before bumping to `goblade-matice v0.2.0`. Public Go APIs are unchanged. Applications staying on `go.laravel.com v0.3.0` can continue on `v0.1.x`, which receives security fixes until 17 Mar 2027.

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
