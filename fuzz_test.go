package icons_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/bowerbird-si/goblade-icons"
)

func FuzzLookupAndRender(f *testing.F) {
	for _, seed := range []struct{ name, class, key, value, source string }{
		{"demo-dot", "frame", "data-x", `" $0 \0 ${0} <script>`, "<svg/>"},
		{"demo-flags.be", "0", "role", "img", "<svg><path/></svg>"},
		{"demo-.private", "", "title", "", "<svg/>"},
		{"../secret", "", "title", "", "<svg/>"},
		{"demo-dot", "", "ONload", "a", "<svg/>"},
		{"demo-dot", "", "data-attr", "<", "<svg><!-- sample <svg> --><svg/></svg>"},
		{"demo-dot", "", "defer", "false", "<svg/>"},
		{"demo-dot", "", "class", "", "<svg><foreignObject/></svg>"},
	} {
		f.Add(seed.name, seed.class, seed.key, seed.value, seed.source)
	}
	f.Fuzz(func(t *testing.T, name, class, key, value, source string) {
		if len(name)+len(class)+len(key)+len(value)+len(source) > 8192 {
			t.Skip()
		}
		reg := mustBuild(t, icons.NewBuilder().Set(icons.FromLookup("demo", "demo", func(key string) (string, bool) {
			if strings.HasPrefix(key, "/") || strings.Contains(key, "..") || strings.ContainsAny(key, "\\\x00") {
				t.Fatalf("unsafe lookup %q", key)
			}
			return source, true
		})))
		svg, err := reg.SVG(name, class, icons.NewAttributes().Set(key, value).Set("title", value))
		if err != nil {
			for _, expected := range []error{icons.ErrInvalidName, icons.ErrNotFound, icons.ErrInvalidSVG, icons.ErrInvalidAttribute, icons.ErrDeferred} {
				if errors.Is(err, expected) {
					return
				}
			}
			t.Fatal(err)
		}
		if strings.HasPrefix(strings.ToLower(key), "on") {
			t.Fatalf("accepted event attribute %q", key)
		}
		output := svg.ToHTML()
		if output != svg.ToHTML() {
			t.Fatal("render mutated SVG")
		}
		escaped := strings.NewReplacer("\"", "&quot;", "<", "&lt;", ">", "&gt;").Replace(value)
		if !strings.Contains(output, "<title>"+escaped+"</title>") {
			t.Fatalf("plain title changed into markup: %q", output)
		}
		if len(output) > (len(source)+1)*(100+12*(len(key)+len(value)+len(class))) {
			t.Fatalf("unbounded output: %d bytes", len(output))
		}
		if _, err = svg.Attr(key, value); err != nil {
			t.Fatal(err)
		}
	})
}
