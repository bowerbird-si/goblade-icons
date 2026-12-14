package icons

import "strings"

func trimPHP(text string) string { return strings.Trim(text, " \t\n\r\x00\x0b") }

func cleanSVG(text string) string {
	text = trimPHP(text)
	if xml, ok := strings.CutPrefix(text, "<?xml"); ok {
		decl, rest, found := strings.Cut(xml, "?>")
		if found && decl != "" && !strings.Contains(decl, "\n") {
			return trimPHP(rest)
		}
	}
	return text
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
