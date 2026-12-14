package icons_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/bowerbird-si/goblade-icons"
)

func mustBuild(t testing.TB, b *icons.Builder) *icons.Icons {
	t.Helper()
	reg, err := b.Build()
	if err != nil {
		t.Fatal(err)
	}
	return reg
}

func mustSVG(t testing.TB) func(*icons.SVG, error) *icons.SVG {
	t.Helper()
	return func(svg *icons.SVG, err error) *icons.SVG {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return svg
	}
}

func shapes(t testing.TB, source string) *icons.Icons {
	t.Helper()
	return mustBuild(t, icons.NewBuilder().Set(icons.FromStatic("shape", "shape", []icons.Entry{{Name: "dot", SVG: source}})))
}

func TestTitlesAndFluentAttributeSafety(t *testing.T) {
	reg := shapes(t, "<svg/>")
	input := `A <b> & " $0 \0 ${0}`
	svg := mustSVG(t)(reg.SVGWith("shape-dot", icons.NewAttributes().Set("role", "old").Set("title", input)))
	want := `<svg role="img" title="A <b> & &quot; $0 \0 ${0}"><title>A &lt;b&gt; & &quot; $0 \0 ${0}</title></svg>`
	if got := svg.ToHTML(); got != want || got != svg.String() {
		t.Fatalf("got %s, want %s", got, want)
	}
	if role, _ := svg.Attributes().Get("role"); role.String() != "old" || svg.Contents() != "<svg/>" {
		t.Fatal("render mutated SVG")
	}
	svg = mustSVG(t)(svg.Attr("data-plain", `a"b`))
	svg = mustSVG(t)(svg.AttrValue("data-raw", icons.TrustedValue(`a"b`)))
	svg = mustSVG(t)(svg.Flag("x-cloak"))
	if !strings.Contains(svg.ToHTML(), `data-plain="a&quot;b" data-raw="a"b" x-cloak`) {
		t.Fatal(svg.ToHTML())
	}
	for _, key := range []string{"", "1x", "é", "x y", "x=y", "x\x00", "ONload", "onclick", "only"} {
		if _, err := svg.Attr(key, "x"); !errors.Is(err, icons.ErrInvalidAttribute) {
			t.Errorf("fluent key %q: %v", key, err)
		}
		if _, err := reg.SVGWith("shape-dot", icons.NewAttributes().Flag(key)); !errors.Is(err, icons.ErrInvalidAttribute) {
			t.Errorf("bare key %q: %v", key, err)
		}
	}
}

func TestTrustedTitleReplacement(t *testing.T) {
	reg := shapes(t, "<svg />")
	title := `<b>$0|\0|${0}|${00}|$00|$99|\9|${01}|\\|\$|$100|${001}</b>`
	svg := mustSVG(t)(reg.SVGWith("shape-dot", icons.NewAttributes().SetTrusted("title", icons.Trusted(title))))
	open := `<svg title="` + title + `" role="img" >`
	want := open + "<title><b>" + strings.Repeat(open+"|", 5) + `|||\|$|0|${001}</b></title></svg>`
	if got := svg.ToHTML(); got != want {
		t.Fatalf("got %s\nwant %s", got, want)
	}
}

func TestInsertionBoundaries(t *testing.T) {
	source := `<svg data-existing="a > b"><!-- example <svg> --><![CDATA[text <svg>]]><svg/></svg>`
	reg := shapes(t, "\x00\v\r \n<?xml version=\"1.0\"?>\r\n"+source+"\t\x00")
	svg := mustSVG(t)(reg.SVGWith("shape-dot", icons.NewAttributes().Set("title", "A < B")))
	want := `<svg title="A < B" role="img" data-existing="a > b"><title>A &lt; B</title><!-- example <svg> --><![CDATA[text <svg>]]><svg title="A < B" role="img"><title>A &lt; B</title></svg></svg>`
	if got := svg.ToHTML(); got != want || svg.Contents() != source {
		t.Fatalf("got %s, want %s", got, want)
	}
	reg = shapes(t, `<!-- lead --><svg><title>Preexisting</title><desc>Label</desc><filter><feGaussianBlur/></filter></svg><!-- tail -->`)
	mustSVG(t)(reg.Icon("shape-dot"))
}

func TestRejectsMalformedSVG(t *testing.T) {
	for _, source := range []string{
		"", "<", "<svg", "<svg>", "<svg><g></svg>", "<svg><g/></svg></svg>", "<svg/><svg/>",
		"x<svg/>", "<svg/>x", "<g/>", "<SVG/>", "<svg><foreignObject/></svg>", "<svg><script/></svg>", "<svg><style/></svg>",
		"<svg><title><g/></title></svg>", "<svg><desc><!-- comment --></desc></svg>", "<svg><title><![CDATA[x]]></title></svg>",
		"<![CDATA[x]]><svg/>", "<svg><![CDATA[x</svg>", "<!DOCTYPE svg><svg/>", "<?xml\nversion='1.0'?><svg/>", "<?xml?><svg/>",
		"<svg><!-->x--></svg>", "<svg><!--->x--></svg>", "<svg><!--x--y--></svg>", "<svg><!--x---></svg>", "<svg><!--x</svg>",
		"<svg foo=x/>", "<svg foo/>", "<svg foo='x\"/>", "<svg foo='<'/>", "<svg a='x'b='y'/>", "<svg / >", "<svg></svg x>",
	} {
		t.Run(source, func(t *testing.T) {
			_, err := shapes(t, source).Icon("shape-dot")
			if !errors.Is(err, icons.ErrInvalidSVG) {
				t.Fatalf("got %v", err)
			}
		})
	}
}

func TestDeferredAttributes(t *testing.T) {
	reg := shapes(t, "<svg/>")
	attrs := icons.NewAttributes().SetBool("defer", false)
	svg := mustSVG(t)(reg.SVGWith("shape-dot", attrs))
	if svg.ToHTML() != "<svg/>" {
		t.Fatal(svg)
	}
	if _, ok := svg.Attributes().Get("defer"); ok {
		t.Fatal("defer survived")
	}
	for _, invalid := range []icons.Attributes{attrs.Flag("defer"), attrs.Set("defer", "false"), attrs.SetBool("defer", true)} {
		if _, err := reg.SVGWith("shape-dot", invalid); !errors.Is(err, icons.ErrDeferred) {
			t.Fatalf("got %v", err)
		}
	}
	if _, err := svg.Attr("defer", "1"); !errors.Is(err, icons.ErrDeferred) {
		t.Fatalf("got %v", err)
	}
	if _, err := svg.Flag("defer"); !errors.Is(err, icons.ErrDeferred) {
		t.Fatalf("got %v", err)
	}
}

func TestLookupPrefixesAndFallbacks(t *testing.T) {
	reg := mustBuild(t, icons.NewBuilder().Sets(
		icons.FromStatic("default", "", []icons.Entry{{Name: "foreign-flag", SVG: "<svg/>"}}),
		icons.FromStatic("brand", "fas", []icons.Entry{
			{Name: "fas", SVG: "<svg/>"}, {Name: "circle-check", SVG: "<svg><circle/></svg>"},
			{Name: "flags/be", SVG: "<svg/>"},
		}).Fallback("flags.be"),
		icons.FromStatic("brand-circle", "fas-circle", []icons.Entry{{Name: "check", SVG: "<svg><path/></svg>"}}),
	).Fallback("foreign-flag"))
	for input, name := range map[string]string{
		"fas": "fas", "fas-circle-check": "check", "fas-missing": "flags.be", "unknown": "foreign-flag",
	} {
		svg := mustSVG(t)(reg.Icon(input))
		if svg.Name() != name {
			t.Errorf("%s resolved to %s", input, svg.Name())
		}
	}
	exact := mustSVG(t)(reg.SVGExact("fas", "circle-check", "", icons.Attributes{}))
	if exact.Contents() != "<svg><circle/></svg>" || !reg.Has("fas-flags.be") || reg.Has("fas-missing") {
		t.Fatal("unexpected membership")
	}
	if _, err := reg.SVGExact("fas", "missing", "", icons.Attributes{}); !errors.Is(err, icons.ErrNotFound) {
		t.Fatalf("exact lookup tried a fallback: %v", err)
	}
	for _, invalid := range []string{"", "../secret", "fas-..private", "fas-.be", "fas-foo/bar", "a\\b", "é", "a b", "a.", ".a"} {
		if _, err := reg.Icon(invalid); !errors.Is(err, icons.ErrInvalidName) || reg.Has(invalid) {
			t.Errorf("invalid lookup %q: %v", invalid, err)
		}
	}
}

func TestRegistryValidation(t *testing.T) {
	demo := icons.FromStatic("demo", "demo", []icons.Entry{{Name: "dot", SVG: "<svg/>"}})
	for _, tc := range []struct {
		builder *icons.Builder
		want    error
	}{
		{icons.NewBuilder().Set(nil), icons.ErrInvalidName},
		{icons.NewBuilder().Set(icons.FromLookup("x", "x", nil)), icons.ErrInvalidName},
		{icons.NewBuilder().Set(icons.FromStatic("", "x", nil)), icons.ErrInvalidName},
		{icons.NewBuilder().Set(icons.FromStatic("x", "not.valid", nil)), icons.ErrInvalidName},
		{icons.NewBuilder().Sets(demo, icons.FromStatic("demo", "x", nil)), icons.ErrDuplicateSet},
		{icons.NewBuilder().Sets(demo, icons.FromStatic("x", "demo", nil)), icons.ErrDuplicateSet},
		{icons.NewBuilder().Set(demo.Fallback("missing")), icons.ErrUnknownFallback},
		{icons.NewBuilder().Set(demo.Fallback("../dot")), icons.ErrUnknownFallback},
		{icons.NewBuilder().Set(demo.Fallback("dot")).Fallback("demo-missing"), icons.ErrUnknownFallback},
	} {
		if _, err := tc.builder.Build(); !errors.Is(err, tc.want) {
			t.Errorf("got %v, want %v", err, tc.want)
		}
	}
	cleared := mustBuild(t, icons.NewBuilder().Set(demo.Fallback("dot").Fallback("")).Fallback("0"))
	if _, err := cleared.Icon("demo-missing"); !errors.Is(err, icons.ErrNotFound) {
		t.Fatal(err)
	}
}

type packagedSet int

func (p packagedSet) IconSetMeta() (int, string, string, string, string, string) {
	return int(p), "package", "pkg", "project v1", "MIT", "Notice text"
}

func (packagedSet) IconSetEntries() [][2]string {
	return [][2]string{{"z", `<svg><circle/></svg>`}, {"a/b", `<svg><rect/></svg>`}}
}

func TestEnumeratesRegisteredSets(t *testing.T) {
	set := icons.MustFromPackage(packagedSet(1))
	notice := set.Notices()[0]
	reg := mustBuild(t, icons.NewBuilder().Sets(set, icons.FromLookup("dynamic", "d", func(string) (string, bool) {
		return "", false
	}).Notice(notice)))
	if set.Provenance() != "project v1" || !reflect.DeepEqual(reg.Names("pkg"), []string{"a/b", "z"}) || len(reg.Names("d")) != 0 {
		t.Fatal("incorrect catalogue")
	}
	if got := mustSVG(t)(reg.Icon("pkg-a.b")).ToHTML(); got != `<svg><rect/></svg>` {
		t.Fatalf("pkg-a.b rendered %q", got)
	}
	if got := mustSVG(t)(reg.Icon("pkg-z")).ToHTML(); got != `<svg><circle/></svg>` {
		t.Fatalf("pkg-z rendered %q", got)
	}
	if sets := reg.Sets(); len(sets) != 2 || sets[0].Name() != "package" || sets[1].Prefix() != "d" {
		t.Fatal("registration order changed")
	}
	if got := reg.Notices(); !reflect.DeepEqual(got, []icons.Notice{notice}) {
		t.Fatal(got)
	}
	if _, err := icons.FromPackage(packagedSet(2)); err == nil {
		t.Fatal("accepted unknown package format")
	}
	for _, set := range []icons.StaticSet{nil, (*packagedSet)(nil)} {
		if _, err := icons.FromPackage(set); !errors.Is(err, icons.ErrInvalidName) {
			t.Fatalf("nil package returned %v", err)
		}
	}
}

func TestXMLDeclarationValidation(t *testing.T) {
	valid := []string{
		`<?xml version="1.0"?><svg/>`,
		`<?xml version='1.0' encoding='UTF-8' standalone='no'?><svg/>`,
		`<?xml version="1.1" encoding="UTF-8" ?><svg/>`,
	}
	for _, src := range valid {
		if got := mustSVG(t)(shapes(t, src).Icon("shape-dot")).ToHTML(); got != "<svg/>" {
			t.Fatalf("valid decl %q produced %q", src, got)
		}
	}
	invalid := []string{
		`<?xml version='1.0?><svg/>`,
		`<?xml invalid?><svg/>`,
		`<?xml-stylesheet href='icons.css'?><svg/>`,
		"<?xml version=\"1.0\"\n?><svg/>",
		`<?xml version="2.0"?><svg/>`,
		`<?xml version="1.0" standalone="maybe"?><svg/>`,
	}
	for _, src := range invalid {
		if _, err := shapes(t, src).Icon("shape-dot"); !errors.Is(err, icons.ErrInvalidSVG) {
			t.Fatalf("accepted malformed declaration %q (err=%v)", src, err)
		}
	}
}

func TestBuildValidatesFallbackSVG(t *testing.T) {
	setBad := icons.FromStatic("demo", "demo", []icons.Entry{
		{Name: "bad", SVG: "<not-svg/>"},
	}).Fallback("bad")
	if _, err := icons.NewBuilder().Set(setBad).Build(); !errors.Is(err, icons.ErrInvalidSVG) {
		t.Fatalf("set fallback invalid SVG returned %v", err)
	}
	globalBad := icons.FromStatic("demo", "demo", []icons.Entry{
		{Name: "bad", SVG: "<script/>"},
	})
	if _, err := icons.NewBuilder().Set(globalBad).Fallback("demo-bad").Build(); !errors.Is(err, icons.ErrInvalidSVG) {
		t.Fatalf("global fallback invalid SVG returned %v", err)
	}
}

func TestEmptyPrefixAndLeadingHyphenNames(t *testing.T) {
	reg := mustBuild(t, icons.NewBuilder().Set(
		icons.FromStatic("default", "", []icons.Entry{
			{Name: "dot", SVG: `<svg id="dot"/>`},
			{Name: "-dot", SVG: `<svg id="-dot"/>`},
		}),
	))
	if got := mustSVG(t)(reg.Icon("-dot")).Name(); got != "-dot" {
		t.Fatalf("got name %q, want -dot", got)
	}
	if !reg.Has("-dot") {
		t.Fatal("Has(-dot) returned false")
	}
	onlyHyphen := mustBuild(t, icons.NewBuilder().Set(
		icons.FromStatic("default", "", []icons.Entry{{Name: "-dot", SVG: `<svg id="-dot"/>`}}),
	))
	if !onlyHyphen.Has("-dot") {
		t.Fatal("Has(-dot) returned false when only -dot registered")
	}
}

func TestLongHyphenatedLookupIsLinear(t *testing.T) {
	b := icons.NewBuilder()
	for i := range 9 {
		p := string(rune('a' + i))
		b.Set(icons.FromStatic("s"+p, "p"+p, []icons.Entry{{Name: "dot", SVG: "<svg/>"}}))
	}
	reg := mustBuild(t, b)
	if reg.Has(strings.Repeat("-", 32768)) {
		t.Fatal("unexpected match")
	}
}

func TestAttributesAndSourcesAreIndependent(t *testing.T) {
	base := icons.NewAttributes().Set("x", "base").Flag("x").Label("label")
	copy := base.Set("x", "copy").Without("role").Size(18).Decorative()
	reg := shapes(t, "<svg/>")
	baseSVG := mustSVG(t)(reg.SVGWith("shape-dot", base))
	copySVG := mustSVG(t)(reg.SVGWith("shape-dot", copy))
	if baseSVG.ToHTML() != `<svg x="base" x role="img" aria-label="label"/>` ||
		copySVG.ToHTML() != `<svg x="copy" x aria-label="label" width="18" height="18" aria-hidden="true"/>` {
		t.Fatalf("%s / %s", baseSVG, copySVG)
	}
	entries := []icons.Entry{{Name: "dot", SVG: "<svg/>"}}
	set := icons.FromStatic("demo", "demo", entries)
	entries[0].SVG = "invalid"
	reg = mustBuild(t, icons.NewBuilder().Set(set))
	*set = *set.Class("later")
	*reg.Sets()[0] = *set
	if got := mustSVG(t)(reg.Icon("demo-dot")).ToHTML(); got != "<svg/>" {
		t.Fatal(got)
	}
}

func TestFilesystemSources(t *testing.T) {
	reg := mustBuild(t, icons.NewBuilder().Set(icons.FromFS("demo", "demo", fstest.MapFS{
		"flags/be.svg": {Data: []byte("<svg/>")},
		"bad.svg":      {Data: []byte{0xff}},
	})))
	if !reg.Has("demo-flags.be") || reg.Has("demo-bad") || reg.Has("demo-../bad") {
		t.Fatal("unexpected filesystem resolution")
	}
	if len(reg.Names("demo")) != 0 {
		t.Fatal("filesystem source should not enumerate")
	}
}
