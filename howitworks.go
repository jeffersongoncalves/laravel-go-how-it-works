// Package howitworks stores "how it works" steps for Laravel for Go: an icon, a translatable
// title and description, an order and an active flag, with Active/Ordered scopes and locale
// fallback.
package howitworks

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"
)

// Step is one step of a "how it works" section.
type Step struct {
	ID          int64                 `json:"id"`
	Icon        *string               `json:"icon"` // icon name or class, free text
	Title       db.JSON[Translations] `json:"title"`
	Description db.JSON[Translations] `json:"description"`
	Order       int64                 `json:"order"`
	IsActive    bool                  `json:"is_active"`
	CreatedAt   *time.Time            `json:"created_at"`
	UpdatedAt   *time.Time            `json:"updated_at"`
}

func (Step) TableName() string { return "how_it_works_steps" }

// Active narrows q to active steps.
func Active(q *model.Builder[Step]) *model.Builder[Step] { return q.WhereEq("is_active", true) }

// Ordered sorts q by the order column, ascending.
func Ordered(q *model.Builder[Step]) *model.Builder[Step] { return q.OrderBy("order") }

// Steps returns the active steps in order: the usual query for a page. Add conditions
// before Get.
func Steps() *model.Builder[Step] { return Ordered(Active(model.Query[Step]())) }

// Package registers the steps migration and the locales.
type Package struct {
	Locales Locales
}

// New returns the package.
func New() *Package { return &Package{Locales: ParseLocales("", "", "")} }

// Register reads the locales from the env and adds the migration.
func (p *Package) Register(app *laravel.Registrar) error {
	env := app.Env()
	p.Locales = ParseLocales(env.String("APP_AVAILABLE_LOCALES", ""), env.String("APP_LOCALE", ""), env.String("APP_FALLBACK_LOCALE", ""))
	app.Services(p)
	app.Migrations(Migrations...)
	return nil
}

// From returns the registered package.
func From(ctx context.Context) *Package { return laravel.ServicesOf[*Package](ctx) }

// Translate returns the text of locale with the registered fallback locale, then any
// non-empty text. "" when empty.
func Translate(ctx context.Context, t Translations, locale string) string {
	return t.TranslateWith(locale, From(ctx).Locales.Fallback)
}

// Migrations creates how_it_works_steps; Register adds it.
var Migrations = []db.Migration{{Name: "2026_12_09_100000_create_how_it_works_steps_table", Run: createTable}}

func createTable(ctx context.Context) error {
	return schema.Create(ctx, "how_it_works_steps", func(t *schema.Blueprint) {
		t.ID()
		t.String("icon").Nullable()
		t.JSON("title")
		t.JSON("description")
		t.Integer("order").Unsigned().Default(0)
		t.Boolean("is_active").Default(true).Index()
		t.Timestamps()
	})
}
