package blade_test

import (
	"fmt"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade-icons"
	"github.com/bowerbird-si/goblade-icons/blade"
)

func demo(t testing.TB, opts ...blade.Option) *goblade.Environment {
	t.Helper()
	return environment(t, icons.NewBuilder().Set(icons.FromStatic("demo", "demo", []icons.Entry{
		{Name: "dot", SVG: "<svg><path/></svg>"},
	}).Class("set").Fallback("dot")).Class("global"), opts...)
}

func environment(t testing.TB, builder *icons.Builder, opts ...blade.Option) *goblade.Environment {
	t.Helper()
	reg, err := builder.Build()
	if err != nil {
		t.Fatal(err)
	}
	return goblade.NewEnvironment(blade.Extensions(reg, opts...)...)
}

func checkHTML(t testing.TB, env *goblade.Environment, source string, data map[string]any, want string) {
	t.Helper()
	got, err := env.RenderString(source, data)
	if err != nil || got != want {
		t.Fatalf("%s\ngot  %s (%v)\nwant %s", source, got, err, want)
	}
}

func TestRendersHelperDirectiveAndComponents(t *testing.T) {
	env := demo(t)
	checkHTML(t, env,
		`{{ svg('demo-dot', 'helper') }}|@svg('demo-dot', 'directive')|<x-icon name="demo-dot" class="component" />|<x-demo-dot class="prefix" x-cloak />`,
		nil,
		`<svg class="global set helper"><path/></svg>|<svg class="global set directive"><path/></svg>|<svg class="global set component"><path/></svg>|<svg x-cloak="1" class="global set prefix"><path/></svg>`)
	for _, expression := range []string{
		`{{ svg('demo-dot', {'z': 3, '0': 'x-cloak', 'a': false}) }}`,
		`@svg('demo-dot', {'z': 3, '0': 'x-cloak', 'a': false})`,
	} {
		checkHTML(t, env, expression, nil, `<svg z="3" x-cloak a="" class="global set"><path/></svg>`)
	}
	for _, expression := range []string{
		`{{ svg('demo-dot', 'extra', {'class': 'verbatim', 'z': 3}) }}`,
		`@svg('demo-dot', 'extra', {'class': 'verbatim', 'z': 3})`,
	} {
		checkHTML(t, env, expression, nil, `<svg class="verbatim" z="3"><path/></svg>`)
	}
}

func TestBladeValuesAlwaysUsePlainText(t *testing.T) {
	env := demo(t)
	templates := []string{
		`{{ svg('demo-dot', {'title': LABEL, 'data-label': LABEL}) }}`,
		`@svg('demo-dot', {'title': LABEL, 'data-label': LABEL})`,
		`<x-icon name="demo-dot" :title="LABEL" :data-label="LABEL" />`,
		`<x-demo-dot :title="LABEL" :data-label="LABEL" />`,
	}
	const raw = `$0 \0 ${0} <script> " '`
	const plainAttr = `$0 \0 ${0} <script> &quot; '`
	const plainTitle = `$0 \0 ${0} &lt;script&gt; &quot; '`
	const escaped = `$0 \0 ${0} &lt;script&gt; &quot; &#039;`
	for _, tc := range []struct {
		expression  string
		value       any
		attr, title string
	}{
		{"label", raw, plainAttr, plainTitle},
		{"label", goblade.TrustedHTML(raw), plainAttr, plainTitle},
		{"label", goblade.StringableAttribute(raw), plainAttr, plainTitle},
		{"label", goblade.EscapableAttribute{Text: raw, Escape: true}, plainAttr, plainTitle},
		{"e(label)", raw, escaped, escaped},
	} {
		for _, template := range templates {
			want := `<svg title="` + tc.attr + `" data-label="` + tc.attr + `" class="global set" role="img"><title>` + tc.title + `</title><path/></svg>`
			checkHTML(t, env, strings.ReplaceAll(template, "LABEL", tc.expression), map[string]any{"label": tc.value}, want)
		}
	}
}

func TestDynamicAttributesAndRejection(t *testing.T) {
	env := demo(t)
	data := map[string]any{"attrs": map[string]any{"title": "A < B", "data-active": true, "data-number": 1.5}}
	for _, source := range []string{`@svg('demo-dot', attrs)`, `{{ svg('demo-dot', attrs) }}`} {
		checkHTML(t, env, source, data, `<svg data-active="1" data-number="1.5" title="A < B" class="global set" role="img"><title>A &lt; B</title><path/></svg>`)
		checkHTML(t, env, source, map[string]any{"attrs": map[uint64]string{^uint64(0): "x-cloak"}},
			`<svg x-cloak class="global set"><path/></svg>`)
	}
	for _, source := range []string{
		`{{ svg() }}`, `@svg(42)`, `@svg('demo-dot', 1, {})`, `@svg('demo-dot', '', {}, 0)`,
		`{{ svg('demo-dot', {'0': true}) }}`, `@svg('demo-dot', {'ONload': 'x'})`,
		`@svg('demo-dot', {'defer': true})`, `@svg('demo-dot', {'title': bad})`,
		`{{ svg('demo-dot', {'title': bad}) }}`, `<x-icon name="demo-dot" :title="bad" />`,
		`<x-demo-dot :title="bad" />`, `<x-icon />`,
	} {
		for _, bad := range []any{nil, []string{"x"}, map[string]string{"x": "y"}} {
			if _, err := env.RenderString(source, map[string]any{"bad": bad}); err == nil {
				t.Errorf("accepted %T in %s", bad, source)
			}
		}
	}
}

func TestMissingPrefixComponentDoesNotUseFallback(t *testing.T) {
	env := demo(t)
	if _, err := env.RenderString("<x-demo-missing />", nil); err == nil {
		t.Fatal("prefix component used fallback")
	}
	checkHTML(t, env, `@svg('demo-missing')`, nil, `<svg class="global set"><path/></svg>`)
}

func TestPrefixComponentReadsCallbackOnce(t *testing.T) {
	var reads atomic.Int32
	env := environment(t, icons.NewBuilder().Set(icons.FromLookup("demo", "demo", func(key string) (string, bool) {
		return "<svg/>", key == "dot" && reads.Add(1) == 1
	})))
	checkHTML(t, env, "<x-demo-dot />", nil, "<svg/>")
	if reads.Load() != 1 {
		t.Fatal("callback read more than once")
	}
}

func TestLongestRegisteredPrefix(t *testing.T) {
	env := environment(t, icons.NewBuilder().Sets(
		icons.FromStatic("brand", "brand", []icons.Entry{
			{Name: "set", SVG: `<svg id="short"/>`}, {Name: "set-dot", SVG: `<svg id="other"/>`},
		}),
		icons.FromStatic("brand-set", "brand-set", []icons.Entry{{Name: "dot", SVG: `<svg id="long"/>`}}),
	))
	checkHTML(t, env, `<x-brand-set-dot />|<x-brand-set />|@svg('brand-set-dot')`, nil,
		`<svg id="long"/>|<svg id="short"/>|<svg id="long"/>`)
}

func TestComponentOptions(t *testing.T) {
	env := demo(t, blade.WithSetComponents(false), blade.WithIconComponent("glyph"))
	checkHTML(t, env, `<x-glyph name="demo-dot" />|@svg('demo-dot')`, nil,
		`<svg class="global set"><path/></svg>|<svg class="global set"><path/></svg>`)
	for _, source := range []string{`<x-demo-dot />`, `<x-icon name="demo-dot" />`} {
		if _, err := env.RenderString(source, nil); err == nil {
			t.Errorf("unexpectedly rendered %s", source)
		}
	}
	env = demo(t, blade.WithoutIconComponent())
	checkHTML(t, env, "<x-demo-dot />", nil, `<svg class="global set"><path/></svg>`)
	if _, err := env.RenderString(`<x-icon name="demo-dot" />`, nil); err == nil {
		t.Fatal("generic component was installed")
	}
}

func TestPositionalBareFlagsAndNamedStringTypes(t *testing.T) {
	type iconName string
	type iconClass string
	env := demo(t)
	for _, src := range []string{
		`{{ svg('demo-dot', ['x-cloak', 'x-data']) }}`,
		`@svg('demo-dot', ['x-cloak', 'x-data'])`,
	} {
		checkHTML(t, env, src, nil, `<svg x-cloak x-data class="global set"><path/></svg>`)
	}
	for _, src := range []string{
		`{{ svg('demo-dot', 'extra', ['x-cloak', 'x-data']) }}`,
		`@svg('demo-dot', 'extra', ['x-cloak', 'x-data'])`,
	} {
		checkHTML(t, env, src, nil, `<svg x-cloak x-data class="global set extra"><path/></svg>`)
	}
	data := map[string]any{"name": iconName("demo-dot"), "cls": iconClass("named"), "flags": []string{"x-cloak"}}
	checkHTML(t, env, `{{ svg(name, cls, flags) }}|@svg(name, cls, flags)|<x-icon :name="name" :class="cls" />`, data,
		`<svg x-cloak class="global set named"><path/></svg>|<svg x-cloak class="global set named"><path/></svg>|<svg class="global set named"><path/></svg>`)
}

func TestComponentAttributeLimit(t *testing.T) {
	env := demo(t)
	attrs := make(goblade.Attributes, 257)
	for i := range attrs {
		attrs[i] = goblade.Attribute{Name: fmt.Sprintf("a%d", i), Value: "x"}
	}
	bag, err := goblade.NewAttributeBag(attrs...)
	if err != nil {
		t.Fatal(err)
	}
	for _, src := range []string{`<x-demo-dot {{ bag }} />`, `<x-icon name="demo-dot" {{ bag }} />`} {
		if _, err := env.RenderString(src, map[string]any{"bag": bag}); err == nil {
			t.Fatalf("accepted 257 component attributes in %s", src)
		}
	}
}
