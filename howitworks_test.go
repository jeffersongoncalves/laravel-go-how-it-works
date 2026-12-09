package howitworks_test

import (
	"encoding/json"
	"maps"
	"slices"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	hiw "github.com/jeffersongoncalves/laravel-go-how-it-works"
)

func newApp(t *testing.T, env map[string]string) *laraveltest.Client {
	t.Helper()
	vars := map[string]string{"DATABASE_URL": "sqlite::memory:"}
	for k, v := range env {
		vars[k] = v
	}
	return laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{hiw.New()},
	}, laraveltest.Env(vars), laraveltest.RefreshDatabase)
}

func create(t *testing.T, client *laraveltest.Client, title hiw.Translations, order int64, active bool) hiw.Step {
	t.Helper()
	s := hiw.Step{
		Title:       db.NewJSON(title),
		Description: db.NewJSON(hiw.Translations{"en": "Sign up in seconds."}),
		Order:       order,
		IsActive:    active,
	}
	if err := model.Create(client.Context(), &s); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestStoresAndRetrievesTranslationsPerLocale(t *testing.T) {
	client := newApp(t, nil)
	ctx := client.Context()
	s := hiw.Step{
		Title:       db.NewJSON(hiw.Translations{"en": "Create an account", "pt_BR": "Crie uma conta"}),
		Description: db.NewJSON(hiw.Translations{"en": "Sign up in seconds.", "pt_BR": "Cadastre-se em segundos."}),
		IsActive:    true,
	}
	if err := model.Create(ctx, &s); err != nil {
		t.Fatal(err)
	}
	got, err := model.Find[hiw.Step](ctx, s.ID)
	if err != nil {
		t.Fatal(err)
	}
	if v := hiw.Translate(ctx, got.Title.V, "en"); v != "Create an account" {
		t.Errorf("en = %q", v)
	}
	if v := hiw.Translate(ctx, got.Title.V, "pt_BR"); v != "Crie uma conta" {
		t.Errorf("pt_BR = %q", v)
	}
	if v := hiw.Translate(ctx, got.Description.V, "pt_BR"); v != "Cadastre-se em segundos." {
		t.Errorf("description pt_BR = %q", v)
	}
	if got.Icon != nil || got.CreatedAt == nil {
		t.Errorf("icon %v, created_at %v", got.Icon, got.CreatedAt)
	}
}

func TestFallsBackToTheFallbackLocale(t *testing.T) {
	client := newApp(t, map[string]string{"APP_FALLBACK_LOCALE": "en"})
	ctx := client.Context()
	s := create(t, client, hiw.Translations{"en": "Create an account"}, 0, true)
	got, _ := model.Find[hiw.Step](ctx, s.ID)
	if v := hiw.Translate(ctx, got.Title.V, "pt_BR"); v != "Create an account" {
		t.Errorf("pt_BR = %q", v)
	}
	if v := got.Title.V.Get("pt_BR"); v != "" {
		t.Errorf("exact pt_BR = %q", v)
	}
}

func TestScopesActiveSteps(t *testing.T) {
	client := newApp(t, nil)
	create(t, client, hiw.Translations{"en": "On"}, 0, true)
	create(t, client, hiw.Translations{"en": "Off"}, 0, false)
	if n, err := hiw.Active(model.Query[hiw.Step]()).Count(client.Context()); err != nil || n != 1 {
		t.Errorf("active = %d, %v", n, err)
	}
}

func TestScopesStepsOrderedByTheOrderColumn(t *testing.T) {
	client := newApp(t, nil)
	second := create(t, client, hiw.Translations{"en": "Second"}, 2, true)
	first := create(t, client, hiw.Translations{"en": "First"}, 1, true)
	create(t, client, hiw.Translations{"en": "Hidden"}, 0, false)
	ids, err := hiw.Steps().Pluck[int64](client.Context(), "id")
	if err != nil || !slices.Equal(ids, []int64{first.ID, second.ID}) {
		t.Errorf("ids = %v, %v", ids, err)
	}
}

func TestRegistersTheLocales(t *testing.T) {
	client := newApp(t, map[string]string{"APP_AVAILABLE_LOCALES": "en, pt_BR"})
	l := hiw.From(client.Context()).Locales
	if !slices.Equal(l.Available, []string{"en", "pt_BR"}) || l.Fallback != "en" {
		t.Errorf("locales = %+v", l)
	}
	if l := hiw.ParseLocales("", "pt_BR", "pt_BR"); !slices.Equal(l.Available, []string{"pt_BR"}) || l.Fallback != "pt_BR" {
		t.Errorf("APP_LOCALE only = %+v", l)
	}
}

func TestRegistersTheMigrationAndCreatesTheTable(t *testing.T) {
	client := newApp(t, nil)
	if _, err := model.Query[hiw.Step]().Count(client.Context()); err != nil {
		t.Fatal(err)
	}
}

func TestTranslationsFallbackAndJSONShape(t *testing.T) {
	tr := hiw.Translations{"en": "Create an account", "pt_BR": "Crie uma conta"}
	if tr.TranslateWith("es", "en") != "Create an account" || tr.TranslateWith("pt_BR", "en") != "Crie uma conta" {
		t.Error("fallback to en")
	}
	only := hiw.Translations{"pt_BR": "Crie uma conta", "en": ""}
	if only.TranslateWith("es", "en") != "Crie uma conta" {
		t.Error("fallback to any")
	}
	if (hiw.Translations{}).TranslateWith("en", "en") != "" {
		t.Error("empty")
	}
	var set hiw.Translations
	set.Set("pt_BR", "Olá").Set("en", "Hi")
	// The column holds a plain locale → text object, like the PHP package.
	stored, _ := db.NewJSON(set).Value()
	var back map[string]string
	if err := json.Unmarshal([]byte(stored.(string)), &back); err != nil || !maps.Equal(back, map[string]string{"en": "Hi", "pt_BR": "Olá"}) {
		t.Errorf("stored = %v, %v", stored, err)
	}
	if !slices.Equal(set.Locales(), []string{"en", "pt_BR"}) {
		t.Errorf("locales %v", set.Locales())
	}
}
