package icons_test

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bowerbird-si/goblade-icons"
)

func readCases[T any](t *testing.T, name string) []T {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "conformance", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct{ Cases []T }
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	return fixture.Cases
}

func phpRegistry() *icons.Builder {
	defaults := icons.FromStatic("default", "local", []icons.Entry{
		{Name: "default-icon", SVG: "<svg><path/></svg>"},
		{Name: "foreign-flag", SVG: `<svg><path d="x"/></svg>`},
	}).Class("default")
	demo := icons.FromStatic("demo", "demo", []icons.Entry{
		{Name: "dot", SVG: " \n<?xml version=\"1.0\"?> \n<svg stroke-width=\"2\"><svg/></svg>\n "},
		{Name: "flags/be", SVG: `<svg><path d="be"/></svg>`},
	}).Class("set").Attributes(icons.NewAttributes().SetInt("z", 2).SetInt("height", 2).Flag("set-flag")).Fallback("flags.be")
	return icons.NewBuilder().Sets(defaults, demo).Class(" base ").
		Attributes(icons.NewAttributes().SetInt("z", 1).Flag("global-flag")).Fallback("default-icon")
}

func TestMatchesPinnedPHPFactory(t *testing.T) {
	type setup struct {
		name, class string
		attrs       icons.Attributes
	}
	empty := icons.NewAttributes()
	inputs := map[string]setup{
		"merge-nested-xml":         {"demo-dot", "ico", empty.SetInt("z", 3).Set("stroke-width", "1.5").Flag("x-cloak")},
		"array-class-boolean":      {"demo-flags.be", "", empty.Set("class", "verbatim").SetBool("hidden", true).SetBool("data-b", false)},
		"class-leading-zeros":      {"demo-flags.be", "0", empty},
		"unknown-prefix":           {"foreign-flag", "", empty},
		"set-fallback":             {"demo-missing", "fallback", empty},
		"global-fallback":          {"unknown-missing", "", empty.Set("data-x", `<&"`)},
		"missing-without-fallback": {"unknown-missing", "", empty},
		"title-role-order":         {"default-icon", "", empty.Set("role", "old").Set("title", `A & B "`)},
		"trusted-title-backref":    {"default-icon", "", empty.SetTrusted("title", "$0 <b>")},
		"fluent-overwrite":         {"demo-flags.be", "", empty.SetInt("width", 16)},
	}
	cases := readCases[struct {
		ID  string
		Out json.RawMessage
	}](t, "factory")
	if len(cases) != len(inputs) || len(cases) != 10 {
		t.Fatalf("got %d factory fixtures", len(cases))
	}
	for _, fixture := range cases {
		t.Run(fixture.ID, func(t *testing.T) {
			input, ok := inputs[fixture.ID]
			if !ok {
				t.Fatalf("unhandled factory case %q", fixture.ID)
			}
			builder := phpRegistry()
			if fixture.ID == "missing-without-fallback" {
				builder.Fallback("")
			}
			reg := mustBuild(t, builder)
			svg, err := reg.SVG(input.name, input.class, input.attrs)
			if fixture.ID == "missing-without-fallback" {
				var want struct{ Error string }
				if decodeErr := json.Unmarshal(fixture.Out, &want); decodeErr != nil || want.Error != "not-found" {
					t.Fatalf("invalid missing fixture %s", fixture.Out)
				}
				if !errors.Is(err, icons.ErrNotFound) {
					t.Fatalf("want ErrNotFound, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if fixture.ID == "fluent-overwrite" {
				svg, err = svg.AttrValue("width", icons.Int(24))
				svg = mustSVG(t)(svg, err)
				svg, err = svg.AttrValue("data-foo", icons.TrustedValue(`a"b`))
				svg = mustSVG(t)(svg, err)
				svg, err = svg.Flag("x-cloak")
				svg = mustSVG(t)(svg, err)
			}
			var want string
			if err := json.Unmarshal(fixture.Out, &want); err != nil {
				t.Fatal(err)
			}
			if got := svg.ToHTML(); got != want {
				t.Fatalf("got  %s\nwant %s", got, want)
			}
		})
	}
}

type dirStaticSet struct {
	name, prefix string
	entries      [][2]string
}

func (d dirStaticSet) IconSetMeta() (int, string, string, string, string, string) {
	return 1, d.name, d.prefix, d.name, "MIT", ""
}

func (d dirStaticSet) IconSetEntries() [][2]string { return d.entries }

func loadDirStaticSet(t *testing.T, name, prefix, dir string) *icons.IconSet {
	t.Helper()
	var entries [][2]string
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".svg") {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		key := strings.TrimSuffix(filepath.ToSlash(rel), ".svg")
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		entries = append(entries, [2]string{key, string(raw)})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	set, err := icons.FromPackage(dirStaticSet{name: name, prefix: prefix, entries: entries})
	if err != nil {
		t.Fatal(err)
	}
	return set
}

func TestPackagedSetsMatchPHPDigests(t *testing.T) {
	root := os.Getenv("GOBLADE_SETS_DIR")
	if root == "" {
		root = os.Getenv("OXBLADE_SETS_DIR")
	}
	if root == "" {
		t.Skip("set GOBLADE_SETS_DIR or OXBLADE_SETS_DIR to the generated set checkout")
	}
	builder := icons.NewBuilder()
	for _, set := range []struct{ name, prefix string }{{"heroicons", "heroicon"}, {"lucide", "lucide"}} {
		paths := []string{
			filepath.Join(root, set.name, "svg"),
			filepath.Join(root, "sets", set.name, "svg"),
			filepath.Join(root, "crates", "oxblade-"+set.name, "svg"),
		}
		found := false
		for _, path := range paths {
			if stat, err := os.Stat(path); err == nil && stat.IsDir() {
				builder.Set(loadDirStaticSet(t, set.name, set.prefix, path))
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("missing %s SVG data in %s", set.name, root)
		}
	}
	reg := mustBuild(t, builder)
	empty := icons.NewAttributes()
	inputs := map[string]icons.Attributes{
		"heroicon-outline-home": empty.SetInt("height", 24).Set("aria-label", "Home"),
		"heroicon-micro-home":   empty.Set("title", "Home & away"),
		"lucide-map-pin":        empty.Set("stroke-width", "1.5").Flag("x-cloak"),
		"lucide-map":            empty.Set("role", "img").Set("data-currency", "€"),
	}
	names := map[string]string{"heroicon-outline-home": "heroicon-o-home", "heroicon-micro-home": "heroicon-c-home"}
	classes := map[string]string{"heroicon-outline-home": "w-6", "lucide-map-pin": "w-4"}
	cases := readCases[struct {
		ID  string
		Out struct {
			SHA256 string
			Bytes  int
		}
	}](t, "sets")
	if len(cases) != len(inputs) {
		t.Fatalf("got %d set fixtures", len(cases))
	}
	for _, fixture := range cases {
		t.Run(fixture.ID, func(t *testing.T) {
			attrs, ok := inputs[fixture.ID]
			if !ok {
				t.Fatalf("unhandled set case %q", fixture.ID)
			}
			name := names[fixture.ID]
			if name == "" {
				name = fixture.ID
			}
			html := mustSVG(t)(reg.SVG(name, classes[fixture.ID], attrs)).ToHTML()
			digest := fmt.Sprintf("%x", sha256.Sum256([]byte(html)))
			if len(html) != fixture.Out.Bytes || !strings.EqualFold(digest, fixture.Out.SHA256) {
				t.Fatalf("got %d bytes %s, want %d bytes %s", len(html), digest, fixture.Out.Bytes, fixture.Out.SHA256)
			}
		})
	}
}
