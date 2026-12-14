package icons

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Trusted marks application-owned text for PHP's verbatim fluent attributes and title expansion.
type Trusted string

type valueKind uint8

const (
	textKind valueKind = iota
	trustedKind
	boolKind
)

// AttrValue is a plain string, explicitly trusted string, or PHP-style boolean.
type AttrValue struct {
	kind valueKind
	text string
	flag bool
}

// Text returns a plain attribute value.
func Text(value string) AttrValue { return AttrValue{text: value} }

// TrustedValue returns an application-owned attribute value.
func TrustedValue(value string) AttrValue { return AttrValue{kind: trustedKind, text: value} }

// Bool returns a boolean attribute value. PHP renders true as "1" and false as "".
func Bool(value bool) AttrValue { return AttrValue{kind: boolKind, flag: value} }

// Int returns a decimal attribute value.
func Int(value int) AttrValue { return Text(strconv.Itoa(value)) }

// Uint returns an unsigned decimal attribute value.
func Uint(value uint) AttrValue { return Text(strconv.FormatUint(uint64(value), 10)) }

// String returns the attribute's text before HTML interpolation.
func (v AttrValue) String() string {
	if v.kind == boolKind && v.flag {
		return "1"
	}
	return v.text
}

type attribute struct {
	name  string
	value AttrValue
	bare  bool
}

// Attributes is an ordered PHP-style attribute bag. Its zero value is empty.
// Set operations return independent values and preserve existing key positions.
type Attributes struct {
	entries []attribute
}

// NewAttributes returns an empty attribute bag.
func NewAttributes() Attributes { return Attributes{} }

// Set adds or replaces a plain attribute.
func (a Attributes) Set(name, value string) Attributes { return a.SetValue(name, Text(value)) }

// SetValue adds or replaces a typed attribute.
func (a Attributes) SetValue(name string, value AttrValue) Attributes {
	a.entries = slices.Clone(a.entries)
	a.insert(attribute{name: name, value: value})
	return a
}

// SetInt adds a decimal attribute.
func (a Attributes) SetInt(name string, value int) Attributes { return a.SetValue(name, Int(value)) }

// SetBool adds a PHP-style boolean attribute.
func (a Attributes) SetBool(name string, value bool) Attributes { return a.SetValue(name, Bool(value)) }

// SetTrusted adds an explicitly trusted attribute.
func (a Attributes) SetTrusted(name string, value Trusted) Attributes {
	return a.SetValue(name, TrustedValue(string(value)))
}

// Flag appends a bare attribute, like a numeric entry in the PHP attribute array.
func (a Attributes) Flag(name string) Attributes {
	return Attributes{entries: append(slices.Clone(a.entries), attribute{name: name, bare: true})}
}

// Without removes the named value and keeps bare flags.
func (a Attributes) Without(name string) Attributes {
	if _, ok := a.Get(name); !ok {
		return a
	}
	return Attributes{entries: slices.DeleteFunc(slices.Clone(a.entries), func(entry attribute) bool {
		return !entry.bare && entry.name == name
	})}
}

// Size sets both width and height in pixels.
func (a Attributes) Size(px int) Attributes { return a.SetInt("width", px).SetInt("height", px) }

// Label gives an informative icon an accessible name.
func (a Attributes) Label(label string) Attributes {
	return a.Set("role", "img").Set("aria-label", label)
}

// Decorative hides the icon from assistive technology.
func (a Attributes) Decorative() Attributes { return a.Set("aria-hidden", "true") }

// Get returns a named value. Bare flags are excluded.
func (a Attributes) Get(name string) (AttrValue, bool) {
	for _, entry := range a.entries {
		if !entry.bare && entry.name == name {
			return entry.value, true
		}
	}
	return AttrValue{}, false
}

func (a *Attributes) insert(entry attribute) {
	if !entry.bare {
		for i, old := range a.entries {
			if !old.bare && old.name == entry.name {
				a.entries[i] = entry
				return
			}
		}
	}
	a.entries = append(a.entries, entry)
}

func alpha(c byte) bool    { return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' }
func digit(c byte) bool    { return '0' <= c && c <= '9' }
func nameHead(c byte) bool { return alpha(c) || c == '_' }
func nameTail(c byte) bool {
	return nameHead(c) || digit(c) || c == ':' || c == '.' || c == '-'
}

func validateAttribute(name string) error {
	if nameEnd(name, 0) != len(name) || len(name) >= 2 && strings.EqualFold(name[:2], "on") {
		return fmt.Errorf("%w: %q", ErrInvalidAttribute, name)
	}
	return nil
}

func checkDefer(entry attribute) error {
	if entry.name == "defer" && (entry.bare || entry.value != Bool(false)) {
		return fmt.Errorf("%w: %q", ErrDeferred, entry.name)
	}
	return nil
}
