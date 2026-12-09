# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- **IP2Location.io provider**: `"service": "ip2locationio"` looks up the country, region, city, coordinates, UTC offset and ASN over HTTPS without an API key (1,000 lookups a day); an optional free key in `api_key` raises the limit to 50,000 lookups a month

## [v1.1.6] - 2026-12-08

### Added
- **InternetData provider**: `"service": "internetdata"` looks up the country, time zone and ASN over HTTPS without an API key; an optional paid key adds region, city and coordinates. Keyless and keyed answers are cached separately, coordinates are validated, and an exhausted quota applies a long cooldown.
- **Project website**: Feature overview, installation guide and support options at https://eyeskiller.github.io/fail2ban-notifier/.
- **GitHub funding**: Ko-fi sponsorship through `.github/FUNDING.yml`.

### Changed
- Update `github.com/oschwald/maxminddb-golang/v2` to v2.9.1.

## [v1.1.5] - 2026-11-15

### Security
- Build with Go 1.26.11 to fix GO-2026-6859 (CVE-2026-97054) in the standard library. The reported HTTP/1 server crash is not exposed by this client-only application.

### Changed
- Update golang.org/x/term to v0.48.0 and golang.org/x/sys to v0.50.0.

## [v1.1.4] - 2026-11-02

### Fixed
- **ipgeolocation provider**: Updated to v3 API (`/v3/ipgeo`) - the old `/ipgeo` endpoint was deprecated
- **Response mapping**: Fixed field mapping for nested v3 response structure (location.*, asn.*, time_zone.name)
- **Coordinate parsing**: Handle string coordinates from v3 API (were floats in v1)
- **Rate limit detection**: Preserve HTTP 429 status errors so cooldown logic works correctly

### Changed
- **ipgeolocation docs**: Updated README and setup wizard to reflect free plan (1,000 requests/day)
- **Dependencies**: Updated golang.org/x/term to v0.47.0, maxminddb-golang to v2.8.0

### Added
- **ASN field**: ipgeolocation provider now returns ASN number from v3 API

---

## [v1.1.3] - 2026-10-30

### Added
- Persistent GeoIP cache with file locking for better performance
- Multiple GeoIP providers (GeoLite2, ipapi, ipgeolocation, ipwhois) with rate limiting
- HTTP client with improved error handling

### Fixed
- Fixed `notify-enhanced` action placeholders (`<n>` → `<name>`)
- Fixed `<debug_flag>` not expanding correctly in fail2ban actions
- Removed unsupported actionstart/actionstop/actionflush calls
- Fixed broken `[Filter]` section in notify-enhanced.conf

### Changed
- Switched CI/CD to GitHub-hosted runners (free for public repos)
- Added Snyk policy to ignore gopls false positive CVE-2026-42503

### Security
- Hardened GeoIP providers with rate limiting and error handling
- Added persistent cache with file locking

---

## [1.1.2] - 2026-07-06

### Fixed
- **Duplicate connectors in config**: `-init` no longer adds auto-discovered connectors when a sample connector with the same name already exists. Previously, running `-init` would add both the sample `discord` (from `CreateSampleConfig()`) and the auto-discovered `discord` (from the connectors directory), causing the setup wizard and status command to show inconsistent enabled/disabled states.

---

## [1.1.1] - 2026-07-06

### Added
- **Interactive Setup Wizard**: Run `sudo fail2ban-notify -setup` for a fully interactive setup
- **PagerDuty Connector**: New `connectors/pagerduty.sh` script for incident management
- Expanded test coverage (26% → 47% overall)

### Changed
- `install.sh` rewritten to download pre-built binaries (no Go toolchain needed)
- README badges updated, install instructions streamlined
- Go pinned to `1.26.4` in CI/CD for deterministic builds
- All gosec findings suppressed with `#nosec` annotations (0 issues)

---

## [1.1.0] - 2026-07-06

### Added
- **GoReleaser build pipeline**: Automated builds for linux/amd64, arm64, 386, and armv7
- **GitHub Actions CI**: Automated testing, govulncheck, and gosec security scanning
- **Self-hosted runner support**: CI migrated to self-hosted runners
- **Pre-built binary install**: install.sh now downloads binaries from GitHub Releases
- **Unit tests**: 7 new test suites across config, connectors, and geoip packages
- **Email connector**: New `email.py` with SMTP and HTML template support

### Fixed
- **Body.Close() error propagation**: Fixed defer/err shadowing bug in IPAPIService and IPGeolocationService
- **Linter warnings**: Removed unused parameters, simplified closures, fixed empty error handling
- **Shell script hardening**: Added URL validation and improved error handling

### Security
- **Go 1.26.4 upgrade**: Resolves 20+ Go stdlib vulnerabilities
- **gosec audit fixes**: Critical correctness and security fixes

---

## [1.0.0] - 2025-06-07

First stable release of Fail2Ban Notifier.

### Features
- Native support for Slack, Microsoft Teams, Discord, Telegram, and Email
- Custom connector support (run your own scripts)
- Simple config via environment variables
- Designed for multi-server environments
- Instant notifications without setting up a full monitoring stack

---

[v1.1.4]: https://github.com/eyeskiller/fail2ban-notifier/releases/tag/v1.1.4
[v1.1.3]: https://github.com/eyeskiller/fail2ban-notifier/releases/tag/v1.1.3
[1.1.2]: https://github.com/eyeskiller/fail2ban-notifier/releases/tag/1.1.2
[1.1.1]: https://github.com/eyeskiller/fail2ban-notifier/releases/tag/1.1.1
[1.1.0]: https://github.com/eyeskiller/fail2ban-notifier/releases/tag/1.1.0
[1.0.0]: https://github.com/eyeskiller/fail2ban-notifier/releases/tag/1.0.0

[v1.1.5]: https://github.com/eyeskiller/fail2ban-notifier/releases/tag/v1.1.5
[v1.1.6]: https://github.com/eyeskiller/fail2ban-notifier/releases/tag/v1.1.6
