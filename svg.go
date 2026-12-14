package icons

import (
	"fmt"
	"strings"
)

// SVG is a resolved icon. Fluent operations return a new value and rendering is pure.
type SVG struct {
	name, contents string
	attrs          Attributes
	openings       []svgOpening
}

func newSVG(name, contents string, attrs Attributes) (*SVG, error) {
	for i := range attrs.entries {
		entry := &attrs.entries[i]
		if err := validateAttribute(entry.name); err != nil {
			return nil, err
		}
		if err := checkDefer(*entry); err != nil {
			return nil, err
		}
		entry.value.text = escapeQuotes(entry.value.text)
	}
	openings := svgOpenings(contents)
	if len(openings) == 0 {
		return nil, fmt.Errorf("%w: %q", ErrInvalidSVG, name)
	}
	return &SVG{name: name, contents: contents, attrs: attrs.Without("defer"), openings: openings}, nil
}

// Name returns the resolved key without its set prefix.
func (s *SVG) Name() string { return s.name }

// Contents returns the cleaned source before attribute or title insertion.
func (s *SVG) Contents() string { return s.contents }

// Attributes returns the prepared attributes before adding any title role.
func (s *SVG) Attributes() Attributes { return s.attrs }

// Attr sets a plain fluent attribute, like a PHP call to Svg::width.
func (s *SVG) Attr(name, value string) (*SVG, error) { return s.AttrValue(name, Text(value)) }

// AttrValue sets a typed fluent attribute. Trusted values retain quotes verbatim.
func (s *SVG) AttrValue(name string, value AttrValue) (*SVG, error) {
	if err := validateAttribute(name); err != nil {
		return nil, err
	}
	if err := checkDefer(attribute{name: name, value: value}); err != nil {
		return nil, err
	}
	next := *s
	if name == "defer" {
		return &next, nil
	}
	if value.kind == textKind {
		value.text = escapeQuotes(value.text)
	}
	next.attrs = s.attrs.SetValue(name, value)
	return &next, nil
}

// Flag appends a bare SVG attribute.
func (s *SVG) Flag(name string) (*SVG, error) {
	if err := validateAttribute(name); err != nil {
		return nil, err
	}
	if err := checkDefer(attribute{name: name, bare: true}); err != nil {
		return nil, err
	}
	next := *s
	next.attrs = s.attrs.Flag(name)
	return &next, nil
}

func escapeQuotes(text string) string { return strings.ReplaceAll(text, `"`, "&quot;") }

var titleEscape = strings.NewReplacer("<", "&lt;", ">", "&gt;")

// ToHTML returns SVG markup with attributes and titles inserted.
func (s *SVG) ToHTML() string {
	title, titled := s.attrs.Get("title")
	attrs := s.attrs
	if titled {
		attrs = attrs.Set("role", "img")
	}
	var open strings.Builder
	open.WriteString("<svg")
	for _, entry := range attrs.entries {
		open.WriteByte(' ')
		open.WriteString(entry.name)
		if !entry.bare {
			open.WriteString(`="`)
			open.WriteString(entry.value.String())
			open.WriteByte('"')
		}
	}

	titleText := title.String()
	if title.kind != trustedKind {
		titleText = titleEscape.Replace(titleText)
	}
	var out strings.Builder
	out.Grow(len(s.contents))
	written := 0
	for _, tag := range s.openings {
		out.WriteString(s.contents[written:tag.start])
		start := out.Len()
		out.WriteString(open.String())
		if tag.selfClosing && titled {
			out.WriteString(s.contents[tag.nameEnd : tag.end-2])
			out.WriteByte('>')
		} else {
			out.WriteString(s.contents[tag.nameEnd:tag.end])
		}
		matched := out.String()[start:]
		if titled {
			out.WriteString("<title>")
			if title.kind == trustedKind {
				expandReplacement(&out, titleText, matched)
			} else {
				out.WriteString(titleText)
			}
			out.WriteString("</title>")
			if tag.selfClosing {
				out.WriteString("</svg>")
			}
		}
		written = tag.end
	}
	out.WriteString(s.contents[written:])
	return out.String()
}

// String returns the same markup as ToHTML.
func (s *SVG) String() string { return s.ToHTML() }

// PHP's replacement syntax has a full-match group (0) and no captures here.
func expandReplacement(out *strings.Builder, value, matched string) {
	for i := 0; i < len(value); i++ {
		c := value[i]
		if i+1 == len(value) || c != '$' && c != '\\' {
			out.WriteByte(c)
			continue
		}
		next := value[i+1]
		if c == '\\' && (next == '\\' || next == '$') {
			out.WriteByte(next)
			i++
			continue
		}
		start := i + 1
		braced := c == '$' && next == '{'
		if braced {
			start++
		}
		if start >= len(value) || !digit(value[start]) {
			out.WriteByte(c)
			continue
		}
		end := start + 1
		if end < len(value) && digit(value[end]) {
			end++
		}
		if braced && (end >= len(value) || value[end] != '}') {
			out.WriteByte(c)
			continue
		}
		if value[start:end] == "0" || value[start:end] == "00" {
			out.WriteString(matched)
		}
		i = end - 1
		if braced {
			i++
		}
	}
}
