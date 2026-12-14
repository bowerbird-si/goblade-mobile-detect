# Design

Internal notes for maintainers: the spec, decisions, the threat model, plans. Not published on the docs
site.

- `decisions/`: one file per decision (`0001-<slug>.md`): context, decision, consequences.
- `threat-model.md`: required for security-sensitive packages before a release.

## Detection rule provenance

The detector uses the MIT-licensed rule arrays from Mobile Detect 2.8.47,
commit `28e9045958dcaf771f9b56564549d5b174e38b0e`. The directive expansions
follow the behaviour of the MIT-licensed riverskies/laravel-mobile-detect 1.3,
commit `0ddb27d31a4a1148875424426b9feda6598f2f14`. Both licences appear in
[NOTICE](../NOTICE).

Export the arrays with the fixture owner's `scripts/dump-rules.php` and pipe
them through `python3 scripts/translate-rules.py` to regenerate
`rules_generated.go`. The Go script checks the library version, pattern
encoding and supported regex constructs.

The JSON files in `testdata/cases` supply the inputs that the synced PHP
fixtures reference by ID. They come from `conformance/cases` at the source
commit in `parity.toml`. When the source pin changes, copy its corresponding
inputs and run the entire replay. Go-specific expected outputs live in
`testdata/differences.json`.
