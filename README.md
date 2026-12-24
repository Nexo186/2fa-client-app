# 2FA Client

A small desktop app (Go + Wails 3 + Vue) that stores Base32 TOTP secrets
and shows the current 6-digit code for each account, refreshing every
second. Codes follow RFC 6238 (HMAC-SHA1, 30-second window).

## Run / build

Requires Go, Node/npm, the Wails3 CLI, and (for `task` shortcuts) the
`wails3 task` runner that ships with the CLI.

```sh
wails3 dev -config ./build/config.yml -port 9245   # development, hot reload
wails3 task dev                                    # same, via Taskfile
wails3 build                                       # production executable in bin/
```

Plain `go build` also works once the frontend has been built into
`frontend/dist` (it is embedded with `go:embed`); `wails3 build` does
that step for you.

## Tests

```sh
go test ./...
```

## Where the data lives

Accounts and secrets are stored as plain JSON in `accounts.json` inside
the per-user config folder (`2fa-client-app` subfolder of
`os.UserConfigDir()` — e.g. `%AppData%\2fa-client-app` on Windows).

> **Security note:** secrets are stored **unencrypted** in that file
> (file permissions `0600` where the OS honours them). Anyone or
> anything running as your user can read them. Treat the file like a
> password database export: don't sync it to untrusted storage, and
> delete this app's data folder if you uninstall it.

## Layout

- `main.go` — Wails application entry point and window setup.
- `accounts.go` — `AccountService` (bound to the frontend): load/save
  `accounts.json`, add/delete accounts.
- `totp.go` — TOTP code generation (RFC 6238) and secret normalization.
- `frontend/` — Vue 3 + Vite UI; generated service bindings live in
  `frontend/bindings/` (regenerate with `wails3 generate bindings -ts`
  after changing the Go service API).
- `build/` — packaging assets and `config.yml`; product/company info
  there is the source of truth — run
  `wails3 task common:update:build-assets` after editing it.
