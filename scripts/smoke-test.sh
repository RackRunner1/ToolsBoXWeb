#!/usr/bin/env bash
set -euo pipefail

binary="${1:-./server}"
if [ ! -x "$binary" ]; then
  echo "usage: $0 [path-to-tbxm-binary]" >&2
  exit 2
fi

site="$(mktemp -d)"
work="$(mktemp -d)"
pid=""
base=""

cleanup() {
  if [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; then
    kill "$pid" 2>/dev/null || true
    wait "$pid" 2>/dev/null || true
  fi
  rm -rf "$site" "$work"
}
trap cleanup EXIT

mkdir -p "$site/assets" "$site/docs" "$site/empty" "$site/.git" "$site/.well-known"
printf 'home page' > "$site/index.html"
printf 'clean page' > "$site/page.html"
printf 'custom not found' > "$site/404.html"
printf 'body { color: black }' > "$site/assets/site.css"
printf 'docs page' > "$site/docs/index.html"
printf 'contact' > "$site/.well-known/security.txt"
printf 'secret' > "$site/.env"
printf 'git data' > "$site/.git/config"
printf 'outside root' > "$work/outside.txt"

port="$(python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1]); s.close()')"

fail() {
  echo "FAIL: $*" >&2
  exit 1
}

start_server() {
  env TBXM_HOST=127.0.0.1 TBXM_PORT="$port" TBXM_ROOT="$site" TBXM_COMPRESSION=true TBXM_MAINTENANCE=false "$@" "$binary" >"$work/server.log" 2>&1 &
  pid=$!
  base="http://127.0.0.1:${port}"
  for _ in $(seq 1 100); do
    if curl -sS -o /dev/null "$base/" 2>/dev/null; then
      return 0
    fi
    if ! kill -0 "$pid" 2>/dev/null; then
      cat "$work/server.log" >&2
      fail "server exited before becoming ready"
    fi
    sleep 0.1
  done
  cat "$work/server.log" >&2
  fail "server did not become ready on ${base}"
}

stop_server() {
  if [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; then
    kill -TERM "$pid"
    wait "$pid" || fail "server did not exit cleanly on SIGTERM"
  fi
  pid=""
}

http_status() {
  curl -sS -o "$work/body" -w '%{http_code}' "$@"
}

expect_status() {
  local expected="$1"
  shift
  local actual
  actual="$(http_status "$@")"
  [ "$actual" = "$expected" ] || fail "$* -> HTTP $actual, want $expected"
}

expect_body() {
  local expected="$1"
  shift
  expect_status 200 "$@"
  [ "$(cat "$work/body")" = "$expected" ] || fail "$* -> body '$(cat "$work/body")', want '${expected}'"
}

expect_header() {
  local name="$1"
  local expected="$2"
  shift 2
  curl -sS -D "$work/headers" -o /dev/null "$@"
  grep -qi "^${name}: ${expected}" "$work/headers" || fail "$* -> missing header '${name}: ${expected}'"
}

start_server

expect_body "home page" "$base/"
expect_header "Cache-Control" "no-cache" "$base/"
expect_header "X-Content-Type-Options" "nosniff" "$base/"
expect_header "X-Frame-Options" "SAMEORIGIN" "$base/"
expect_header "Referrer-Policy" "strict-origin-when-cross-origin" "$base/"
expect_header "Content-Security-Policy" "base-uri 'self'; frame-ancestors 'self'; object-src 'none'" "$base/"

expect_body "clean page" "$base/page"
expect_body "docs page" "$base/docs/"
expect_body "contact" "$base/.well-known/security.txt"
expect_header "Cache-Control" "public, max-age=3600" "$base/assets/site.css"

expect_status 301 "$base/page.html"
expect_header "Location" "/page" "$base/page.html"
expect_status 301 "$base/index.html"
expect_header "Location" "/" "$base/index.html"
expect_status 301 "$base/docs"
expect_header "Location" "docs/" "$base/docs"

curl -sS -H 'Accept-Encoding: gzip' -D "$work/headers" -o "$work/body.gz" "$base/assets/site.css"
grep -qi '^Content-Encoding: gzip' "$work/headers" || fail "GET /assets/site.css did not return gzip"
[ "$(gzip -dc "$work/body.gz")" = "body { color: black }" ] || fail "GET /assets/site.css gzip body mismatch"

expect_status 404 "$base/missing"
[ "$(cat "$work/body")" = "custom not found" ] || fail "GET /missing did not serve custom 404 page"
expect_status 404 "$base/empty/"
expect_status 404 "$base/.env"
expect_status 404 "$base/.git/config"
expect_status 404 "$base/.DS_Store"

expect_status 404 --path-as-is "$base/..%2foutside.txt"
if grep -q "outside root" "$work/body"; then
  fail "path traversal leaked a file outside the site root"
fi

expect_status 200 -I "$base/"
expect_status 200 -I "$base/page"
expect_status 404 -I "$base/missing"

expect_status 405 -X POST "$base/"
expect_header "Allow" "GET, HEAD" -X POST "$base/"

stop_server

start_server TBXM_MAINTENANCE=true

expect_status 503 "$base/"
expect_header "Retry-After" "3600" "$base/"
expect_header "Cache-Control" "no-store" "$base/"
expect_status 503 "$base/.env"

stop_server

echo "Smoke test passed."
