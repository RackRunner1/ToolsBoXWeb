## Description

<!-- Briefly describe what this PR does and why -->

## Type of Change

<!-- Check the relevant boxes -->

- [ ] Bug fix (`fix`)
- [ ] New feature (`feat`)
- [ ] Documentation (`docs`)
- [ ] Tests (`test`)
- [ ] Style (`style`)
- [ ] Refactor (`refactor`)
- [ ] Performance improvement (`perf`)
- [ ] CI / tooling (`ci`)
- [ ] Maintenance (`chore`)

## Scope

<!-- Which part of the project is affected? (e.g., config, server, web/urls, web/security, web/files, web/maintenance, web/cache, docs, CI) -->

## How to Test

<!-- Describe the steps used to verify this change -->

```sh
go test ./...
go vet ./...
go build ./cmd/tbxm
```

Manual steps:

1.
2.
3.

## Response Examples (if applicable)

<!-- Add relevant curl examples, headers, or status codes for behavior changes -->

## Checklist

<!-- Check each item before requesting a review -->

- [ ] My commits follow the Conventional Commits format
- [ ] `go test ./...` passes
- [ ] `go vet ./...` passes
- [ ] `go build ./cmd/tbxm` succeeds
- [ ] I added or updated tests for behavior changes
- [ ] I tested the affected behavior manually
- [ ] My changes preserve existing security and privacy behavior (`.git`/`.env` filtering, no directory listings, no request or visitor logging)
- [ ] I didn't add third-party dependencies without prior agreement
- [ ] I updated the README when configuration or behavior changed
- [ ] My changes are focused and contain no unrelated edits
- [ ] My code follows the existing project structure and style

## References

<!-- Add related issue numbers: Closes #123, Fixes #456 -->

Closes #
