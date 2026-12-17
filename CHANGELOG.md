# Changelog

All notable changes are recorded here. This project follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [0.2.0] - 2026-12-17

### Changed

- **Breaking:** Upgraded minimum dependencies to `go.laravel.com v0.4.0` and `github.com/bowerbird-si/goblade v0.9.0`.
- Updated the package kit pin to `kit-v0.3.29`.

### Migration

- **Upgrading from `v0.1.x`:** Upgrade your application to `go.laravel.com v0.4.0` and `github.com/bowerbird-si/goblade v0.9.0` before bumping to `goblade-mobile-detect v0.2.0`. Public Go APIs are unchanged. Applications staying on `go.laravel.com v0.3.0` can continue on `v0.1.x`, which receives security fixes until 17 Mar 2027.

## [0.1.0] - 2026-12-14

### Added

- Mobile Detect 2.8.47 phone, tablet, operating system, browser and utility
  rule matching with bounded User-Agent preparation.
- Eight upstream Blade conditional families and rule-key conditions for
  browser, operating system and device checks.
- Request-scoped detection in standalone GoBlade and Laravel for Go.
- Replay of 1,474 PHP fixtures, including an exact record of intentional differences.
