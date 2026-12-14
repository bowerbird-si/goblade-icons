package blade_test

import (
	"strings"
	"testing"

	"github.com/bowerbird-si/goblade"
)

func FuzzBladeRender(f *testing.F) {
	for i := range uint8(8) {
		f.Add(i, `$0 \0 ${0} "' <script> &`, "data-pin")
	}
	f.Add(uint8(2), `" x-on="payload`, "ONload")
	f.Add(uint8(3), "", "width")
	env := demo(f)
	f.Fuzz(func(t *testing.T, mode uint8, label, key string) {
		if len(label)+len(key) > 4096 {
			t.Skip()
		}
		forms := []string{
			`{{ svg('demo-dot', {'title': label}) }}`,
			`@svg('demo-dot', {'title': label})`,
			`<x-icon name="demo-dot" :title="label" />`,
			`<x-demo-dot :title="label" />`,
		}
		value := any(label)
		if mode&4 != 0 {
			value = goblade.TrustedHTML(label)
		}
		wantAttr := strings.ReplaceAll(label, `"`, "&quot;")
		wantTitle := strings.NewReplacer("<", "&lt;", ">", "&gt;").Replace(wantAttr)
		want := `<svg title="` + wantAttr + `" class="global set" role="img"><title>` + wantTitle + `</title><path/></svg>`
		checkHTML(t, env, forms[mode%4], map[string]any{"label": value}, want)
		if strings.HasPrefix(strings.ToLower(key), "on") {
			data := map[string]any{"attrs": map[string]any{key: value}}
			for _, form := range []string{`{{ svg('demo-dot', attrs) }}`, `@svg('demo-dot', attrs)`} {
				if _, err := env.RenderString(form, data); err == nil {
					t.Fatalf("accepted event handler %q", key)
				}
			}
		}
	})
}
