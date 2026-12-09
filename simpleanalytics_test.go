package simpleanalytics_test

import (
	"html/template"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/vite"

	settings "github.com/jeffersongoncalves/laravel-go-settings"

	simpleanalytics "github.com/jeffersongoncalves/laravel-go-simple-analytics"
)

func equal(t *testing.T, got template.HTML, want string) {
	t.Helper()
	if string(got) != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
}

func TestRendersTheScriptWithAValidHostname(t *testing.T) {
	s := simpleanalytics.Settings{Enabled: true, Hostname: new("example.com")}
	equal(t, simpleanalytics.Script(s, "n"), `<script nonce="n" async src="https://scripts.simpleanalyticscdn.com/latest.js" data-hostname="example.com"></script>`)
	s.Hostname = new("not a host")
	if strings.Contains(string(simpleanalytics.Script(s, "")), "data-hostname") {
		t.Fatal("invalid hostname rendered")
	}
	if !strings.Contains(string(simpleanalytics.Noscript(s)), "noscript.gif") {
		t.Fatal("no noscript pixel")
	}
}

func TestRendersNothingWhenDisabled(t *testing.T) {
	equal(t, simpleanalytics.Script(simpleanalytics.Settings{}, ""), "")
	equal(t, simpleanalytics.Noscript(simpleanalytics.Settings{}), "")
}

func TestRenderReadsTheStoredSettingsAndTheNonce(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{settings.New()},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
	ctx := vite.WithCSPNonce(client.Context(), "n")

	html, err := simpleanalytics.Render(ctx)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, html, "")

	configured := simpleanalytics.Settings{Enabled: true, Hostname: new("example.com")}
	if err := settings.Save(ctx, configured); err != nil {
		t.Fatal(err)
	}
	html, err = simpleanalytics.Render(ctx)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, html, string(simpleanalytics.Script(configured, "n")))
	if html == "" {
		t.Fatal("nothing rendered")
	}
}
