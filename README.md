# ToolsBoXWeb

A project by the ToolsBoXCompany.

---

A small Go HTTP server for serving a static website. It supports extensionless
URLs for `.html` files, redirects `.html` URLs to clean URLs, hides `.git` and
`.env` paths, and does not list directory contents.

## Scope and production use

ToolsBoXWeb is useful for testing a site or project. It is intentionally very
limited in features to stay fast and simple.

For production use, it is recommended to:

- bind the server to `127.0.0.1` on a port other than 80 or 443 (the
  `tbxm.service` file uses `127.0.0.1:8000`);
- put [Caddy](https://caddyserver.com) in front as a reverse proxy to
  `127.0.0.1:8000`, to handle HTTPS, the HTTP-to-HTTPS redirect, and HSTS.

Example `Caddyfile`:

```
www.tbxm.org {
    reverse_proxy 127.0.0.1:8000
}
```

## Run

```sh
TBXM_HOST=127.0.0.1 TBXM_PORT=8000 TBXM_ROOT=/var/www/tbxm TBXM_COMPRESSION=true TBXM_MAINTENANCE=false go run ./cmd/tbxm
```

Configuration:

| Variable | Required | Description |
| --- | --- | --- |
| `TBXM_HOST` | yes | Address to bind to |
| `TBXM_PORT` | yes | TCP port (integer from 1 to 65535) |
| `TBXM_ROOT` | yes | Existing directory containing the site; `/` is rejected |
| `TBXM_ALLOW_DOTFILES` | no | Comma-separated dot-prefixed names to serve, e.g. `.nojekyll`; `.ht*` names are rejected (defaults to empty) |
| `TBXM_COMPRESSION` | yes | Gzip text responses (HTML, CSS, JavaScript, JSON, SVG) for clients that accept it (`true` or `false`) |
| `TBXM_MAINTENANCE` | yes | Serve a `503` maintenance page for every request (`true` or `false`) |

The server refuses to start if any required variable is missing or empty, or
if `TBXM_PORT` is not a valid port, except `TBXM_ALLOW_DOTFILES`, which is
optional.

Place an `index.html` in each directory intended to be served. Directories
without one return 404 rather than exposing a file listing.

Missing pages return a `404 Not Found` status and keep the requested URL (no
redirect). The page shown is `404.html` at the site root if it exists, otherwise
a built-in default page.

When `TBXM_MAINTENANCE=true`, every request receives a `503 Service Unavailable`
page with a `Retry-After` header, regardless of the requested path or method.
The page is built into the server binary. Configuration is read at startup, so
after changing `tbxm.service`, apply it with:

```sh
sudo systemctl restart tbxm
```

Set `TBXM_MAINTENANCE=false` and restart again to bring the site back.

Any path segment starting with a `.` returns 404, except names listed in
`TBXM_ALLOW_DOTFILES` and `.well-known`. `.git` and `.env`
files are always blocked, even if listed. This includes names such as `env`,
`env.local`, `env-*`, `env_*`, `*.env`, `*.env.*`, `*.env-*`, `*.env_*`, and
their `~` backups. Backup and secret files are also always blocked: `*~`,
`*.bak`, `*.key`, `*.pem`, `*.sql`, `id_rsa*`, `id_dsa*`, `id_ecdsa*`, and
`id_ed25519*`. Only `GET` and `HEAD` are accepted;
other methods return 405.

## Docker

Build the image locally:

```sh
docker build -t tbxm .
```

Run it with a site mounted at `/var/www/tbxm`:

```sh
docker run --rm -p 127.0.0.1:8000:8000 -v /path/to/site:/var/www/tbxm:ro tbxm
```

The image is based on `scratch` and runs as a non-root user (UID/GID `65532`).
It defaults to `TBXM_HOST=0.0.0.0`, `TBXM_PORT=8000`, `TBXM_ROOT=/var/www/tbxm`,
`TBXM_COMPRESSION=true`, and `TBXM_MAINTENANCE=false`; override them with `-e`
if needed. The mounted site must be readable by UID `65532`.

Each release publishes the image to the GitHub Container Registry as
`ghcr.io/toolsboxcompany/toolsboxweb`, tagged with the release tag, plus `latest`
for stable releases.

## Caching and HTTPS

HTML responses use `Cache-Control: no-cache`; successful non-HTML files are
cached for one hour; error responses use `no-store`. Security response headers
are added by the server. The `Content-Security-Policy` only restricts framing,
`<base>`, and plugins (`<object>`, `<embed>`); it does not restrict scripts or
styles. Camera and microphone access are disabled, and geolocation is limited to
the site itself. TLS and HSTS are intentionally left to a TLS-terminating
reverse proxy, which should also redirect HTTP to HTTPS and set HSTS once HTTPS
is permanently enabled for the domain.

The server accepts at most 1024 simultaneous connections and limits request
headers to 16 KiB. A response is dropped after 60 seconds without progress, or
after one hour in total. Files larger than 1 MiB are compressed on the fly, with a
limited number of compressions running at once; beyond that limit they are sent
uncompressed.

Static files up to 1 MiB are cached in memory together with their gzip-compressed
version (up to 32 MiB total, evicting the least recently used entries); larger
files are streamed from disk. A cache entry is invalidated when the file's
modification time, size, inode, or change time changes, so edits and atomic
replacements are served on the next request.
Responses include an opaque weak `ETag` derived from the file metadata and honor
`If-None-Match` with `304 Not Modified`.

## Logging and privacy

The server does **not** log HTTP requests, URLs, client IP addresses, user
agents, referrers, or other visitor activity. Logs are limited to startup,
shutdown, and operational errors. File errors (403 and 500) are logged at most
once a minute, without the requested path. A reverse proxy or hosting platform may have
its own access logs; disable those separately if visitor-level logging is not
desired.

## Getting help and contributing

| Topic | Where |
| --- | --- |
| Ideas | [GitHub Discussions](https://github.com/ToolsBoXCompany/ToolsBoXMachine/discussions) on `ToolsBoXCompany/ToolsBoXMachine` |
| Help and other questions | [GitHub Discussions](https://github.com/ToolsBoXCompany/ToolsBoXMachine/discussions) on `ToolsBoXCompany/ToolsBoXMachine` |
| Bugs | [Issues](https://github.com/ToolsBoXCompany/ToolsBoXWeb/issues) on `ToolsBoXCompany/ToolsBoXWeb` |
| Fixes and features | [Pull requests](https://github.com/ToolsBoXCompany/ToolsBoXWeb/pulls) on `ToolsBoXCompany/ToolsBoXWeb` |
| Security reports | Email [security@tbxm.org](mailto:security@tbxm.org) or use the [Security tab](https://github.com/ToolsBoXCompany/ToolsBoXWeb/security) of `ToolsBoXCompany/ToolsBoXWeb` |

See [CONTRIBUTING.md](CONTRIBUTING.md) before opening a pull request.

## Development

```sh
go test ./...
go vet ./...
go build ./cmd/tbxm
```

The CI workflow runs tests and `go vet` for pushes and pull requests. Releases
are created manually by running the `Create Release` workflow from `main` or
`server-edition` and providing a release name, a tag (for example `v1.0.0` or
`v1.0.0-beta.1`), and whether it is a pre-release. The workflow creates the tag on the selected commit, generates
a categorized changelog, and builds and publishes the Docker image to GHCR.

For a pre-release, the changelog covers all commits since the latest release
(pre-release or stable). For a stable release, it covers all commits since the
latest stable release, including changes that shipped in pre-releases in
between.

Each release ships `server.sha256` and a signed build provenance attestation.
To verify a downloaded binary:

```sh
sha256sum -c server.sha256
gh attestation verify server --repo ToolsBoXCompany/ToolsBoXWeb
```

## Source layout

- `cmd/tbxm`: executable entry point.
- `internal/config`: environment configuration and validation.
- `internal/server`: HTTP listener, timeouts, logging, and graceful shutdown.
- `internal/web`: composition of the website handler.
- `internal/web/urls`: clean URLs and `.html` redirects.
- `internal/web/security`: `.git`/`.env` filtering and security headers.
- `internal/web/files`: static files without directory listings.
- `internal/web/maintenance`: maintenance page and its embedded default.
- `internal/web/cache`: HTTP cache policy.
- `internal/web/*_test.go`: integration tests grouped by web feature.

## Code of Conduct

This project follows the [Contributor Covenant Code of Conduct](CODE_OF_CONDUCT.md), version 2.1.

## License

Released into the public domain under the [Unlicense](LICENSE).
