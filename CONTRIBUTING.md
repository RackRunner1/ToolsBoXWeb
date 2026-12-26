# Contributing to ToolsBoXWeb

Thanks for your interest in improving ToolsBoXWeb.

ToolsBoXWeb is a small Go HTTP server for serving a static website. It stays
intentionally limited in features to remain fast and simple. Contributions are
welcome, including bug reports, ideas, Go code, tests, documentation, and CI or
tooling improvements.

## Getting help

For questions, ideas, or general help, use the GitHub Discussions of the main
repository: [ToolsBoXCompany/ToolsBoXMachine](https://github.com/ToolsBoXCompany/ToolsBoXMachine/discussions).

For bugs in ToolsBoXWeb, open an issue in this repository.

## Reporting bugs

A useful bug report includes:

- what you expected to happen and what happened instead;
- steps to reproduce the problem;
- the relevant environment variables (`TBXM_HOST`, `TBXM_PORT`, `TBXM_ROOT`,
  `TBXM_COMPRESSION`, `TBXM_MAINTENANCE`, `TBXM_ALLOW_DOTFILES`);
- your operating system and Go version;
- whether a reverse proxy, a custom `404.html`, or a `TBXM_ALLOW_DOTFILES`
  setup is involved;
- any relevant error output.

Remove secrets and private site contents before posting. Do not include `.env`
contents, tokens, or personal data in issues.

## Reporting security issues

Do not open a public issue for security vulnerabilities.

Report them privately using either of these channels:

- email: [security@tbxm.org](mailto:security@tbxm.org);
- GitHub private vulnerability reporting / Security Advisories for this
  repository.

Include a description of the issue, its impact, and steps to reproduce it when
possible. Reports will be handled privately and coordinated before any public
disclosure.

## Scope and project philosophy

ToolsBoXWeb focuses on serving static files safely and simply. Contributions
that fit the project include:

- static file serving without directory listings;
- clean URLs and `.html` redirects;
- filtering of dotfiles, `.git`, and `.env` paths, including the
  `TBXM_ALLOW_DOTFILES` allowlist;
- security headers and response cache policy;
- gzip compression for text responses and the in-memory file cache;
- custom and default `404` and maintenance pages;
- configuration, server lifecycle, and graceful shutdown;
- tests, documentation, scripts, systemd service, and CI/release tooling.

Some areas are intentionally left out of the server itself. If you want to work
on one of these, open an issue or start a discussion first so the design and
scope can be agreed on:

- TLS, HTTPS, HTTP-to-HTTPS redirects, or HSTS (left to a reverse proxy such as
  Caddy);
- authentication, authorization, or user accounts;
- file uploads, CMS features, or dynamic application features;
- request, URL, IP, or visitor logging and analytics (the server intentionally
  does not log visitor activity);
- directory listings;
- heavy dependencies, frameworks, or features that go against the small and
  simple design of the server.

These topics are not permanently closed, but they should be discussed before
significant implementation work starts.

## Development setup

Requirements:

- Go 1.27.5 or newer, as declared in `go.mod`;
- Git;
- for the smoke test: `bash`, `curl`, `gzip`, and `python3`.

Fork the repository on GitHub, then clone your fork:

```sh
git clone git@github.com:<your-username>/ToolsBoXWeb.git
cd ToolsBoXWeb
git remote add upstream git@github.com:ToolsBoXCompany/ToolsBoXWeb.git
```

Create a topic branch:

```sh
git checkout -b fix/clean-urls
```

Keep your branch rebased on the latest `main` from `upstream` before opening or
updating a pull request.

## Build, test, and run

Run the checks from the repository root:

```sh
go test ./...
go vet ./...
go build ./cmd/tbxm
```

Run the server locally:

```sh
TBXM_HOST=127.0.0.1 TBXM_PORT=8000 TBXM_ROOT=/var/www/tbxm TBXM_COMPRESSION=true TBXM_MAINTENANCE=false go run ./cmd/tbxm
```

Manual smoke test:

```sh
./scripts/smoke-test.sh ./tbxm
```

Before opening a pull request, the following are required:

- `go test ./...` passes;
- `go vet ./...` passes;
- `go build ./cmd/tbxm` succeeds;
- the server behavior affected by your change has been tested manually (for
  example clean URLs, redirects, `404` handling, compression, caching, or
  maintenance mode).

## Tests

Every code change must include tests for new behavior or bug fixes. Follow the
existing tests in `internal/config` and `internal/web`, and use the standard
library testing tools and temporary directories or test servers. Tests should
not depend on external network access, external services, or machine-specific
paths.

Documentation-only and CI-only changes do not require new Go tests, but all
existing checks must still pass.

## Coding guidelines

- Prefer the Go standard library. Any new third-party dependency must be
  discussed and explicitly agreed on before it is added.
- Keep the implementation small, simple, and focused. Avoid unnecessary
  abstractions or features outside the project scope.
- Preserve the existing security properties: `.git` and `.env` are always
  blocked, dotfiles are hidden unless allowed, directory listings are never
  served, and visitor activity is not logged.
- Keep `GET` and `HEAD` behavior, cache headers, compression behavior, and
  error pages consistent with the documented behavior.
- Update the README when configuration variables, behavior, or usage change.
- Write code, comments, documentation, commit messages, issues, and pull
  requests in English.
- Keep log messages limited to startup, shutdown, and operational errors. Do
  not add visitor or request logging.

## Commit messages

Use [Conventional Commits](https://www.conventionalcommits.org/) for every
commit. Commits must be in English.

Format:

```text
<type>[(scope)]: <summary>
```

Common types: `feat`, `fix`, `docs`, `test`, `refactor`, `perf`, `ci`, `build`,
`chore`.

Examples:

```text
feat(config): validate allowlist entries
fix(web): redirect html paths to clean urls
docs: document maintenance mode
ci: run race tests before release
```

Keep commits atomic and focused. Use a breaking-change marker (`!` or a
`BREAKING CHANGE:` footer) when a change breaks existing behavior or
configuration.

## Pull requests

- Open pull requests against `main` from a branch in your fork.
- Keep pull requests small and focused: one subject per pull request, without
  unrelated formatting or refactoring changes.
- Write a clear description explaining what changed, why, and how it was
  tested.
- Linking an issue is recommended and helps provide context. For larger
  changes, open or discuss an issue before starting implementation.
- Rebase instead of merging `main` into your branch. Do not include merge
  commits in your pull request.
- Make sure the CI workflow passes; it runs `go test ./...` and `go vet ./...`.
- Push updates to your branch and address review feedback.

Draft pull requests are welcome for early feedback on work in progress.

## Review and response times

ToolsBoXWeb is maintained on a best-effort basis. There is no guaranteed
response time for issues or pull requests; reviews depend on maintainer
availability. Thank you for your patience.

## License

ToolsBoXWeb is released into the public domain under the [Unlicense](LICENSE).
There is no CLA to sign. By contributing, you agree that your contributions are
provided under the same Unlicense.
