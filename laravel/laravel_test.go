package laravel_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade-icons"
	"github.com/bowerbird-si/goblade-icons/blade"
	iconLaravel "github.com/bowerbird-si/goblade-icons/laravel"
	gobladeLaravel "github.com/bowerbird-si/goblade/laravel"
	framework "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
)

func options(t *testing.T, packages ...framework.Package) framework.Options {
	t.Helper()
	return framework.Options{
		Env: config.NewEnv(map[string]string{
			"APP_BASE_PATH": t.TempDir(), "APP_ENV": "production",
			"APP_URL": "https://example.test", "SESSION_DRIVER": "memory",
			"ICONS_CLASS": "from-env", "ICONS_FALLBACK": "demo-dot",
		}),
		Logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
		Packages: packages,
	}
}

func openApp(t *testing.T, packages ...framework.Package) *framework.App {
	t.Helper()
	app, err := framework.New(options(t, packages...))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := app.Close(); err != nil {
			t.Error(err)
		}
	})
	return app
}

func TestPackageSuppliesRegistryAndBlade(t *testing.T) {
	set := icons.FromStatic("demo", "demo", []icons.Entry{{Name: "dot", SVG: "<svg/>"}})
	app := openApp(t, iconLaravel.PackageWithBlade([]*icons.IconSet{set}, iconLaravel.Config{
		Sets:       map[string]iconLaravel.SetConfig{"demo": {Class: "from-set"}},
		Components: []blade.Option{blade.WithIconComponent("glyph")},
	}, gobladeLaravel.WithExtensions(goblade.WithLoader(goblade.MemoryLoader(map[string]string{
		"page": `<x-demo-dot />|{{ svg('demo-dot') }}|@svg('demo-dot')|<x-glyph name="demo-dot" />`,
	})))))
	ctx := app.Context(context.Background())
	reg, err := iconLaravel.FromContext(ctx)
	if err != nil {
		t.Fatal(err)
	}
	svg, err := reg.Icon("unknown")
	const want = `<svg class="from-env from-set"/>`
	if err != nil || svg.ToHTML() != want {
		t.Fatalf("fallback render: %v, %v", svg, err)
	}
	if got, err := gobladeLaravel.Render(ctx, "page", nil); err != nil || got != strings.Repeat(want+"|", 3)+want {
		t.Fatalf("blade render: %q, %v", got, err)
	}
	if _, err := iconLaravel.FromContext(context.Background()); err == nil {
		t.Fatal("expected an error for missing framework context")
	}
}

func TestExplicitConfigurationAndEmbeddedSet(t *testing.T) {
	set := icons.FromStatic("demo", "demo", []icons.Entry{{Name: "dot", SVG: "<svg/>"}}).
		Class("old").Fallback("dot").Attributes(icons.NewAttributes().Size(12))
	files := fstest.MapFS{"flags/be.svg": {Data: []byte("<svg/>")}}
	app := openApp(t, iconLaravel.Package([]*icons.IconSet{set, iconLaravel.EmbeddedSet("flags", "flag", files)}, iconLaravel.Config{
		HasClass: true, HasFallback: true,
		Sets: map[string]iconLaravel.SetConfig{"demo": {HasClass: true, HasFallback: true, HasAttributes: true}},
	}))
	reg, err := iconLaravel.FromContext(app.Context(context.Background()))
	if err != nil {
		t.Fatal(err)
	}
	svg, err := reg.Icon("demo-dot")
	if err != nil || svg.ToHTML() != "<svg/>" || !reg.Has("flag-flags.be") {
		t.Fatalf("configured render: %v, %v", svg, err)
	}
	if _, err := reg.Icon("demo-missing"); !errors.Is(err, icons.ErrNotFound) {
		t.Fatalf("fallback was not cleared: %v", err)
	}
}

func TestInvalidConfigStopsStartup(t *testing.T) {
	set := icons.FromStatic("demo", "demo", []icons.Entry{{Name: "dot", SVG: "<svg/>"}})
	_, err := framework.New(options(t, iconLaravel.Package([]*icons.IconSet{set}, iconLaravel.Config{
		Fallback: "demo-missing",
	})))
	if !errors.Is(err, icons.ErrUnknownFallback) {
		t.Fatal(err)
	}
}

func TestIconCommands(t *testing.T) {
	notice := icons.Notice{Title: "Example icons", SPDX: "MIT", Text: "Notice text\n"}
	sets := []*icons.IconSet{
		icons.FromStatic("demo", "demo", []icons.Entry{{Name: "flags/be", SVG: "<svg/>"}, {Name: "dot", SVG: "<svg/>"}}).Notice(notice),
		icons.FromStatic("default", "", []icons.Entry{{Name: "local", SVG: "<svg/>"}}).Notice(notice),
	}
	app := openApp(t, iconLaravel.Package(sets, iconLaravel.Config{HasFallback: true}))
	invoke := func(args ...string) (string, error) {
		t.Helper()
		var out bytes.Buffer
		err := app.Call(context.Background(), console.New(nil, &out, &out), args...)
		return out.String(), err
	}
	if got, err := invoke("icons:list"); err != nil || got != "demo-dot\ndemo-flags.be\nlocal\n" {
		t.Fatalf("list: %q, %v", got, err)
	}
	if got, err := invoke("icons:licenses"); err != nil || got != "Example icons (MIT)\nNotice text\n" {
		t.Fatalf("licenses: %q, %v", got, err)
	}
	if got, err := invoke("icons:check", "demo-flags.be", "local"); err != nil || got != "" {
		t.Fatalf("check: %q, %v", got, err)
	}
	got, err := invoke("icons:check", "demo-dot", "missing", "demo-absent")
	var exit *console.ExitError
	if !errors.As(err, &exit) || exit.Code != 1 || got != "Icon \"missing\" not found\nIcon \"demo-absent\" not found\n" {
		t.Fatalf("check: %q, %v", got, err)
	}
}

func TestListCommandOnlyEmitsCheckableNames(t *testing.T) {
	sets := []*icons.IconSet{
		icons.FromStatic("brand", "brand", []icons.Entry{
			{Name: "line-dot", SVG: "<svg/>"},
			{Name: "ok", SVG: "<svg/>"},
		}),
		icons.FromStatic("brand-line", "brand-line", []icons.Entry{
			{Name: "star", SVG: "<svg/>"},
		}),
		icons.FromStatic("plain", "", []icons.Entry{
			{Name: "unreachable", SVG: "<svg/>"},
		}),
	}
	app := openApp(t, iconLaravel.Package(sets, iconLaravel.Config{HasFallback: true}))
	invoke := func(args ...string) (string, error) {
		t.Helper()
		var out bytes.Buffer
		err := app.Call(context.Background(), console.New(nil, &out, &out), args...)
		return out.String(), err
	}
	listed, err := invoke("icons:list")
	if err != nil {
		t.Fatal(err)
	}
	if listed != "brand-ok\nbrand-line-star\n" {
		t.Fatalf("listed = %q, want brand-ok + brand-line-star only", listed)
	}
	args := append([]string{"icons:check"}, strings.Fields(listed)...)
	if out, err := invoke(args...); err != nil || out != "" {
		t.Fatalf("icons:check rejected listed names %v: %q (%v)", args[1:], out, err)
	}
}
