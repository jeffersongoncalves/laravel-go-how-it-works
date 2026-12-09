![Laravel Go How It Works](banners/laravel-go-how-it-works.png)

# Laravel Go How It Works

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-how-it-works?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-how-it-works/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-how-it-works/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-how-it-works/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-how-it-works?style=flat-square)](LICENSE.md)

"How it works" steps for [Laravel for Go](https://go.laravel.com):

- **Steps** in a `how_it_works_steps` table: an optional icon, a title and a description, an `order` and an `is_active` flag.
- **Translatable** title and description, stored as a JSON locale map (`{"en":"..","pt_BR":".."}`), the same format as the PHP package, so a database shared with the PHP app reads the same.
- **Locale fallback**: the requested locale, then `APP_FALLBACK_LOCALE`, then any non-empty translation.
- **Scopes**: `Active` and `Ordered`, plus `Steps()` for both.

Go port of [jeffersongoncalves/laravel-how-it-works](https://github.com/jeffersongoncalves/laravel-how-it-works).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-how-it-works
```

```go
import howitworks "github.com/jeffersongoncalves/laravel-go-how-it-works"

laravel.Options{
	Packages: []laravel.Package{howitworks.New()},
}
```

The package registers the `how_it_works_steps` migration and the locales. Run the app's migrations.

| Env | Default | |
|---|---|---|
| `APP_AVAILABLE_LOCALES` | empty | Comma list of the locales you translate into, such as `en,pt_BR` |
| `APP_LOCALE` | `en` | The only locale when `APP_AVAILABLE_LOCALES` is empty |
| `APP_FALLBACK_LOCALE` | `en` | Tried when the requested locale has no text |

## Usage

```go
step := howitworks.Step{
	Icon:        new("user-plus"),
	Title:       db.NewJSON(howitworks.Translations{"en": "Create an account", "pt_BR": "Crie uma conta"}),
	Description: db.NewJSON(howitworks.Translations{"en": "Sign up in seconds."}),
	Order:       1,
	IsActive:    true,
}
err := model.Create(ctx, &step)

steps, err := howitworks.Steps().Get(ctx) // active, by order
for _, s := range steps {
	howitworks.Translate(ctx, s.Title.V, "pt_BR") // "Crie uma conta", with fallback
	s.Title.V.Get("es")                          // "": exact locale only
}

howitworks.From(ctx).Locales.Available // [en pt_BR] from APP_AVAILABLE_LOCALES
```

`Translations` also has `Set(locale, text)`, `Locales()` and `TranslateWith(locale, fallback)`. `Active(q)` and `Ordered(q)` narrow any `model.Query[howitworks.Step]()`.

## Differences from the PHP package

- spatie/laravel-translatable is replaced by the `Translations` map type: same JSON storage, `Translate(ctx, t, locale)` instead of `getTranslation()`. No automatic "current locale": pass the locale. Missing text is `""`, not `null`.
- The table name is fixed (`how_it_works_steps`); PHP lets you rename it in config.
- `available_locales` comes from the `APP_AVAILABLE_LOCALES` env (comma list) instead of the `app.available_locales` config array.
- No model factory; create steps with `model.Create`. Failures come back as `error`.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
