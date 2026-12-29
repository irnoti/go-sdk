# Changelog

All notable changes to this package are documented here. This project follows [Semantic Versioning](https://semver.org/).

## [Unreleased]

- Docs: `docs/RELIABILITY.md` states what you can rely on (versioning, contract tests, breaking changes, retry policy, rate limits, webhooks, SLA), gaps included. No code change.

## [1.2.0] - 2026-12-28

### Changed
- `model` is now optional in AI chat completions: without it the platform uses its default model and names it in the `model` field of the response. Calls that pass `model` work as before.
- Refreshed the API descriptions in the doc comments and `docs/API.md`.

## [1.0.0] - 2026-12-07

### Added
- Initial release: 318 API operations across 25 resources (all services), context-first, standard library only.
