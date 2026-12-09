![Laravel Go Simple Analytics](banners/laravel-go-simple-analytics.png)

# Laravel Go Simple Analytics

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-simple-analytics?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-simple-analytics/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-simple-analytics/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-simple-analytics/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-simple-analytics?style=flat-square)](LICENSE.md)

[Simple Analytics script](https://www.simpleanalytics.com) for [Laravel for Go](https://go.laravel.com), with its settings stored in the database: change them without a deploy.

Go port of [jeffersongoncalves/laravel-simple-analytics](https://github.com/jeffersongoncalves/laravel-simple-analytics). The settings live in the same `settings` rows (group `simple_analytics`), through [laravel-go-settings](https://github.com/jeffersongoncalves/laravel-go-settings), so a PHP app and a Go app can share them.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-simple-analytics
```

Register the settings package (it creates the `settings` table):

```go
import (
	settings "github.com/jeffersongoncalves/laravel-go-settings"
	simpleanalytics "github.com/jeffersongoncalves/laravel-go-simple-analytics"
)

laravel.Options{
	Packages: []laravel.Package{settings.New()},
}
```

## Usage

```go
err := settings.Save(r, simpleanalytics.Settings{
	Enabled:  true,
	Hostname: new("example.com"),
})

// in your layout; "" when disabled
head, err := simpleanalytics.Render(r)
s, err := settings.Get[simpleanalytics.Settings](r)
fallback := simpleanalytics.Noscript(s)
```

`Render` returns a `template.HTML` and adds the request's CSP nonce (`vite.CSPNonce`, set by [laravel-go-security-headers](https://github.com/jeffersongoncalves/laravel-go-security-headers)). `simpleanalytics.Script(settings, nonce)` renders from given settings (`nonce` `""` for none).

The `<noscript>` pixel can't wait for consent: leave it out when a cookie banner holds the script until the visitor agrees, as the PHP package does.

## Settings

`Settings`, json names = row names:

| Setting | Default | Meaning |
|---|---|---|
| `enabled` | `false` | Load the script. |
| `hostname` | `nil` | Report the visits under this hostname (`data-hostname`). Ignored when not a valid hostname. |

Missing rows read as the defaults above (the PHP settings migration's values).

## Errors

The PHP package renders nothing when the settings can't be read; `Render` returns the `error` instead.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
