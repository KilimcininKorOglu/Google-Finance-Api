# Changelog

## [1.2.1] - 2026-12-31

### Added
- Dark theme for the landing page: it follows the device setting, and a button in the header changes it and remembers the choice in a cookie

### Changed
- The live price ticker of the landing page is visible on small screens too, and it keeps moving when the device asks for reduced motion

### Removed
- The "NEW!" label next to the logo and the version and license line in the footer; the version stays in "By the numbers" and the license moved to "About this API"

### Fixed
- On small screens a menu link of the landing page left the menu open and hid the section title under the sticky header

## [1.2.0] - 2026-12-29

### Added
- /v1/transcript/{ticker}: timed transcript of the latest earnings call, with speaker, role and company per passage
- /v1/congress/{ticker}: latest stock trades that members of the US Congress disclosed for the ticker (up to 10)
- /v1/summary/{ticker}: AI-generated outlook with bullish and bearish points and a disclaimer that AI wrote it
- /v1/market/sectors: US equity sector indices

### Changed
- Moved quotes, company profiles, charts, news and market indices to the RPCs of the redesigned Google Finance site
- Earnings events carry their announcement day (2027-01-05) instead of a fiscal quarter label
- Ticker news returns every story Google Finance lists for the ticker instead of three, and crypto news comes from the same per-ticker list as other assets
- Crypto chart points omit volume instead of reporting 0, and the 1D chart starts with the opening-minute bar
- Redesigned the landing page as a 2000-era web portal: gray desktop, beige side columns, a scrolling live price ticker and a yellow explorer box; it loads no web font and fits screens down to 390px
- The Content-Security-Policy no longer allows the font service the old landing page used
- CI runs the test suite, fails on a file gofmt would change and on a cyclomatic complexity above 10
- CI deletes leftover build artifacts and caches every day

### Fixed
- /v1/market/movers, /v1/market/earnings and /v1/market/headlines returned null after Google retired their RPCs
- The landing page returns 404 instead of an empty page when it cannot be read
- A request whose body cannot be encoded stops before it reaches Google
- Failed closes of upstream response bodies and /v1/full parts that fail to decode are logged
- Pinned the golang Docker base image to its multi-arch index digest, so the image builds on arm64 hosts
- Corrected the endpoint and RPC counts on the landing page

### Security
- Sent Strict-Transport-Security on requests that arrive over HTTPS
- Raised Go from 1.25.0 to 1.27.5 in go.mod, the Docker builder and CI: Go 1.25 is no longer supported, and its builds carried 39 standard-library vulnerabilities in code the server calls, some fixed only on newer lines

## [1.1.4] - 2026-08-09

### Added
- Markdown twin of the landing page at /index.html.md, advertised from the page head and the Link header

### Changed
- Generated openapi.json, llms.txt, sitemap.xml and robots.txt from a single endpoint catalog instead of embedded files
- Documented the generated documents in both READMEs

### Fixed
- Listed the missing /v1/live/snapshot endpoint on the landing page
- Declared Vary: X-Forwarded-Proto on documents whose body depends on the forwarded scheme

## [1.1.3] - 2026-07-27

### Changed
- Upgraded Go to 1.25 and updated GitHub Actions
- Synced openapi.json and llms.txt with live routes
- Used strings.SplitSeq in matchETag

### Fixed
- Resolved gosec findings and pinned security scanner versions

## [1.1.2] - 2026-07-27

### Added
- Classification, analyst, and context endpoints for ticker-based data

### Changed
- Improved error handling on write paths and general code cleanup
- Updated documentation for port configuration and endpoint tables

## [1.1.1] - 2026-06-25

### Added
- SVG favicon with hacker terminal chart design
- Dynamic base URL derived from the request host for canonical and Open Graph URLs
- SEO meta tags, JSON-LD schema, llms.txt, sitemap.xml, and robots.txt

### Changed
- ETag and Cache-Control headers for embedded static files
- Docker Compose project name and dedicated host port

### Fixed
- Removed misleading live interval stat from the landing page
- API and SSE responses now send Cache-Control: no-store, and conditional requests parse If-None-Match per RFC 7232

## [1.1.0] - 2026-04-29

### Added
- Landing page with hacker terminal theme, live SSE price feed, and interactive API explorer
- SSE hub pattern for live streaming with single upstream fetch and fan-out broadcast
- OpenAPI 3.1 spec served at /openapi.json
- Dynamic version display via /healthz API
- Security scanning in CI pipeline with govulncheck and gosec

### Changed
- READMEs updated with live demo URL, SSE endpoints, and OpenAPI documentation
- GitHub Actions pinned to immutable SHA hashes
- Docker base images pinned to SHA256 digests
- Docker container now runs as non-root user
- Docker Compose with memory (256M) and CPU (1.0) resource limits
- Expanded .dockerignore with sensitive file patterns

### Fixed
- HTTP server timeouts to prevent Slowloris attacks
- Ticker input validation and URL encoding for safe upstream requests
- Parameter bounds on count/offset query parameters
- Null Google response handling in decoder
- XSS via innerHTML in SSE live feed grid
- Verbose error messages replaced with generic client-facing responses
- Upstream response body capped at 10 MB via io.LimitReader
- SSE connection limit (max 50) to prevent resource exhaustion
- Security headers: X-Frame-Options, CSP, Referrer-Policy, X-Content-Type-Options
- ASCII logo rendering with pre tag to prevent formatter corruption

## [1.0.0] - 2026-04-26

### Added
- Google Finance REST API with 13 endpoints covering quotes, company info, charts, news, financials, and market data
- Support for stocks, crypto, forex, ETFs, and indices across all exchanges including Borsa Istanbul
- Docker support with multi-stage Dockerfile and docker-compose.yml

### Changed
- Docker usage section added to both Turkish and English READMEs
- Version tracking via VERSION file

### Fixed
- CI pipeline with GitHub Actions for build validation and Docker healthcheck
