package icons

import "strings"

func trimPHP(text string) string { return strings.Trim(text, " \t\n\r\x00\x0b") }

func cleanSVG(text string) string {
	text = trimPHP(text)
	if rest, ok := stripXMLDeclaration(text); ok {
		return trimPHP(rest)
	}
	return text
}

// stripXMLDeclaration strips a valid single-line XML declaration (XML 1.0/1.1)
// such as <?xml version="1.0" encoding="UTF-8"?>. Malformed declarations and
// other processing instructions (such as <?xml-stylesheet ...?>) are left in
// place so svgOpenings rejects them with ErrInvalidSVG.
func stripXMLDeclaration(text string) (string, bool) {
	if !strings.HasPrefix(text, "<?xml") {
		return "", false
	}
	decl, rest, found := strings.Cut(text[5:], "?>")
	if !found || strings.ContainsAny(decl, "\n\r") {
		return "", false
	}
	i := skipDeclSpace(decl, 0)
	if i == 0 {
		return "", false
	}
	// Required version pseudo-attribute: version="1.[0-9]+"
	var val string
	var ok bool
	i, val, ok = parseXMLDeclAttr(decl, i, "version")
	if !ok || !validXMLVersion(val) {
		return "", false
	}
	// Optional encoding pseudo-attribute.
	if next := skipDeclSpace(decl, i); next > i && strings.HasPrefix(decl[next:], "encoding") {
		i, val, ok = parseXMLDeclAttr(decl, next, "encoding")
		if !ok || !validXMLEncoding(val) {
			return "", false
		}
	}
	// Optional standalone pseudo-attribute.
	if next := skipDeclSpace(decl, i); next > i && strings.HasPrefix(decl[next:], "standalone") {
		i, val, ok = parseXMLDeclAttr(decl, next, "standalone")
		if !ok || (val != "yes" && val != "no") {
			return "", false
		}
	}
	i = skipDeclSpace(decl, i)
	if i != len(decl) {
		return "", false
	}
	return rest, true
}

func skipDeclSpace(s string, i int) int {
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	return i
}

func parseXMLDeclAttr(s string, i int, name string) (int, string, bool) {
	if !strings.HasPrefix(s[i:], name) {
		return 0, "", false
	}
	i = skipDeclSpace(s, i+len(name))
	if i >= len(s) || s[i] != '=' {
		return 0, "", false
	}
	i = skipDeclSpace(s, i+1)
	if i >= len(s) || (s[i] != '"' && s[i] != '\'') {
		return 0, "", false
	}
	quote := s[i]
	i++
	start := i
	for i < len(s) && s[i] != quote {
		i++
	}
	if i >= len(s) {
		return 0, "", false
	}
	return i + 1, s[start:i], true
}

func validXMLVersion(v string) bool {
	if !strings.HasPrefix(v, "1.") || len(v) < 3 {
		return false
	}
	for i := 2; i < len(v); i++ {
		if v[i] < '0' || v[i] > '9' {
			return false
		}
	}
	return true
}

func validXMLEncoding(v string) bool {
	if len(v) == 0 {
		return false
	}
	c0 := v[0]
	if !((c0 >= 'A' && c0 <= 'Z') || (c0 >= 'a' && c0 <= 'z')) {
		return false
	}
	for i := 1; i < len(v); i++ {
		c := v[i]
		if !((c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '.' || c == '_' || c == '-') {
			return false
		}
	}
	return true
}

type svgOpening struct {
	start, nameEnd, end int
	selfClosing         bool
}

// Scan insertion boundaries without reserializing the source. The allowlist
// excludes elements that can change HTML parsing modes around inserted values.
func svgOpenings(source string) []svgOpening {
	var openings []svgOpening
	var stack []string
	cursor := 0
	for {
		offset := strings.IndexByte(source[cursor:], '<')
		if offset < 0 {
			break
		}
		start := cursor + offset
		if len(stack) == 0 && trimPHP(source[cursor:start]) != "" {
			return nil
		}
		rest := source[start:]
		parentTextOnly := len(stack) > 0 && (stack[len(stack)-1] == "title" || stack[len(stack)-1] == "desc")
		if comment, ok := strings.CutPrefix(rest, "<!--"); ok {
			body, _, closed := strings.Cut(comment, "-->")
			if !closed || parentTextOnly || strings.HasPrefix(body, ">") ||
				strings.HasPrefix(body, "->") || strings.Contains(body, "--") || strings.HasSuffix(body, "-") {
				return nil
			}
			cursor = start + 4 + len(body) + 3
			continue
		}
		if cdata, ok := strings.CutPrefix(rest, "<![CDATA["); ok {
			end := strings.Index(cdata, "]]>")
			if end < 0 || len(stack) == 0 || parentTextOnly {
				return nil
			}
			cursor = start + 9 + end + 3
			continue
		}
		closing := strings.HasPrefix(rest, "</")
		nameStart := 1
		if closing {
			nameStart++
		}
		nameEnd := nameEnd(rest, nameStart)
		if nameEnd < 0 {
			return nil
		}
		name := rest[nameStart:nameEnd]
		if !allowedSVGElement(name) {
			return nil
		}
		if closing {
			end := skipSpace(rest, nameEnd)
			if end >= len(rest) || rest[end] != '>' || len(stack) == 0 || stack[len(stack)-1] != name {
				return nil
			}
			stack = stack[:len(stack)-1]
			cursor = start + end + 1
			continue
		}
		if parentTextOnly || len(stack) == 0 && (name != "svg" || len(openings) != 0) {
			return nil
		}
		end, selfClosing := openTagEnd(rest, nameEnd)
		if end < 0 {
			return nil
		}
		cursor = start + end
		if name == "svg" {
			openings = append(openings, svgOpening{start, start + nameEnd, cursor, selfClosing})
		}
		if !selfClosing {
			stack = append(stack, name)
		}
	}
	if len(stack) != 0 || trimPHP(source[cursor:]) != "" {
		return nil
	}
	return openings
}

func nameEnd(text string, from int) int {
	if from >= len(text) || !nameHead(text[from]) {
		return -1
	}
	end := from + 1
	for end < len(text) && nameTail(text[end]) {
		end++
	}
	return end
}

func skipSpace(text string, cursor int) int {
	for cursor < len(text) {
		switch text[cursor] {
		case ' ', '\t', '\n', '\r':
			cursor++
		default:
			return cursor
		}
	}
	return cursor
}

func openTagEnd(text string, cursor int) (int, bool) {
	for {
		before := cursor
		cursor = skipSpace(text, cursor)
		if cursor == len(text) {
			return -1, false
		}
		if text[cursor] == '>' {
			return cursor + 1, false
		}
		if strings.HasPrefix(text[cursor:], "/>") {
			return cursor + 2, true
		}
		if cursor == before {
			return -1, false
		}
		cursor = nameEnd(text, cursor)
		if cursor < 0 {
			return -1, false
		}
		cursor = skipSpace(text, cursor)
		if cursor >= len(text) || text[cursor] != '=' {
			return -1, false
		}
		cursor = skipSpace(text, cursor+1)
		if cursor >= len(text) || text[cursor] != '\'' && text[cursor] != '"' {
			return -1, false
		}
		quote := text[cursor]
		cursor++
		for cursor < len(text) && text[cursor] != quote && text[cursor] != '<' {
			cursor++
		}
		if cursor == len(text) || text[cursor] != quote {
			return -1, false
		}
		cursor++
	}
}

func allowedSVGElement(name string) bool {
	switch name {
	case "svg", "a", "circle", "clipPath", "defs", "desc", "ellipse", "filter", "g",
		"image", "line", "linearGradient", "marker", "mask", "path", "pattern", "polygon",
		"polyline", "radialGradient", "rect", "stop", "symbol", "text", "textPath",
		"title", "tspan", "use", "view", "feBlend", "feColorMatrix", "feComponentTransfer",
		"feComposite", "feConvolveMatrix", "feDiffuseLighting", "feDisplacementMap",
		"feDistantLight", "feDropShadow", "feFlood", "feFuncA", "feFuncB", "feFuncG",
		"feFuncR", "feGaussianBlur", "feImage", "feMerge", "feMergeNode", "feMorphology",
		"feOffset", "fePointLight", "feSpecularLighting", "feSpotLight", "feTile",
		"feTurbulence":
		return true
	default:
		return false
	}
}
