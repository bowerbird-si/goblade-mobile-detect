# goblade-mobile-detect

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/goblade-mobile-detect/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/goblade-mobile-detect/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/goblade-mobile-detect) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/goblade-mobile-detect/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%201%2C474%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`riverskies/laravel-mobile-detect`](https://github.com/riverskies/laravel-mobile-detect):
use device verdicts in GoBlade conditionals or Laravel for Go handlers.

Community package, not affiliated with Laravel.

## Quick start

```sh
go get github.com/bowerbird-si/goblade-mobile-detect
```

```go
engine := goblade.New(mobiledetect.Option())
detector := mobiledetect.FromUserAgent("Mozilla/5.0 (iPhone) Mobile Safari/604.1")
ctx := mobiledetect.WithDetector(context.Background(), detector)
html, err := engine.RenderString(
    "@mobile Phone @elsemobile Other @endmobile",
    nil, goblade.WithContext(ctx),
)
```

See the [runnable example](example_test.go) and [getting started guide](docs/getting-started.md).
In Laravel for Go, install the [package and request middleware](docs/laravel.md).

## PHP parity

<!-- kit:parity -->
Follows [riverskies/laravel-mobile-detect](https://github.com/riverskies/laravel-mobile-detect) 1.3 (commit `0ddb27d31a4a`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 67 | 40 | 27 | 0 | 1,474 | 2026-12-14 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/goblade-mobile-detect/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- A tag inside a quoted echo or immediately after a word stays literal.
  In templates, use GoBlade expressions and the `mobile_detect` helpers.
- Install the Laravel integration explicitly. Read the detector from the
  request context and build a new detector for different header inputs.
  `Is(key)` replaces the magic methods and gives the same answer in any order.
- Use `MatchingRules()` to inspect detection and the original request for raw
  headers. The public API covers built-in classification, with version parsing,
  letter grades, capture state and arbitrary PCRE outside its scope.

See the [migration guide](docs/migrating-from-php.md) for the API map and
[fixture differences](testdata/differences.json) for the exact expected outputs.

## Installation and configuration

The [documentation](docs/index.md) covers standalone GoBlade, Laravel for Go,
rule keys, header precedence and cache behavior.

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/goblade-mobile-detect` | `go.laravel.com` v0.4.0 | v0.4.0 | v0.4.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
28 tests · 1,474 PHP fixtures · 2 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

The directive families follow [riverskies/laravel-mobile-detect](https://github.com/riverskies/laravel-mobile-detect).
The classification rules come from [mobiledetect/mobiledetectlib](https://github.com/serbanghita/Mobile-Detect).
Both licences appear in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->
