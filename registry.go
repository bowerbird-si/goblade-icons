package icons

import (
	"errors"
	"fmt"
	"io/fs"
	"reflect"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"
)

// Version is the package release.
const Version = "0.2.0"

var (
	// ErrNotFound means the requested icon and any applicable fallback are absent.
	ErrNotFound = errors.New("icon not found")
	// ErrInvalidName means a lookup key, set name, or prefix is invalid.
	ErrInvalidName = errors.New("invalid icon name")
	// ErrInvalidAttribute means an SVG attribute is invalid or unsafe to insert.
	ErrInvalidAttribute = errors.New("invalid SVG attribute")
	// ErrInvalidSVG means the source is outside the inline SVG subset.
	ErrInvalidSVG = errors.New("unsupported inline SVG source")
	// ErrDuplicateSet means two sets have the same name or prefix.
	ErrDuplicateSet = errors.New("duplicate icon set or prefix")
	// ErrUnknownFallback means a configured fallback does not resolve exactly.
	ErrUnknownFallback = errors.New("unknown fallback icon")
	// ErrDeferred means deferred icons are requested without a stack implementation.
	ErrDeferred = errors.New("deferred icons are not supported")
)

// Notice credits a set's artwork or upstream wrapper.
type Notice struct{ Title, SPDX, Text string }

// Entry pairs a slash-separated lookup key with application-owned SVG.
type Entry struct{ Name, SVG string }

// StaticSet describes a generated data package without importing the renderer.
type StaticSet interface {
	IconSetMeta() (format int, name, prefix, source, license, notice string)
	IconSetEntries() [][2]string
}

// IconSet is an icon source and its defaults. Its configuration methods return copies.
type IconSet struct {
	name, prefix, source, class, fallback string
	attrs                                 Attributes
	notices                               []Notice
	keys                                  []string
	lookup                                func(string) (string, bool)
}

// FromPackage reads generated data in format 1 with its provenance and notice.
func FromPackage(set StaticSet) (*IconSet, error) {
	if value := reflect.ValueOf(set); !value.IsValid() || value.Kind() == reflect.Pointer && value.IsNil() {
		return nil, fmt.Errorf("%w: nil static set", ErrInvalidName)
	}
	format, name, prefix, source, license, notice := set.IconSetMeta()
	if format != 1 {
		return nil, fmt.Errorf("icon set %q uses unsupported data format %d", name, format)
	}
	data := set.IconSetEntries()
	entries := make([]Entry, 0, len(data))
	for _, pair := range data {
		entries = append(entries, Entry{Name: pair[0], SVG: pair[1]})
	}
	return FromStatic(name, prefix, entries).Source(source).Notice(Notice{source, license, notice}), nil
}

// MustFromPackage is FromPackage for application startup with generated data.
func MustFromPackage(set StaticSet) *IconSet {
	result, err := FromPackage(set)
	if err != nil {
		panic(err)
	}
	return result
}

// FromStatic creates an enumerable set from trusted entries. Input order is immaterial.
func FromStatic(name, prefix string, entries []Entry) *IconSet {
	data := make(map[string]string, len(entries))
	for _, entry := range entries {
		data[entry.Name] = entry.SVG
	}
	keys := make([]string, 0, len(data))
	for key := range data {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	set := FromLookup(name, prefix, func(key string) (string, bool) {
		svg, ok := data[key]
		return svg, ok
	})
	set.keys = keys
	return set
}

// FromLookup creates a non-enumerable set. The callback receives validated
// slash-separated keys and must support concurrent calls when the registry is shared.
func FromLookup(name, prefix string, fn func(key string) (string, bool)) *IconSet {
	return &IconSet{name: name, prefix: prefix, lookup: fn}
}

// FromFS loads trusted key.svg files from the provided filesystem on demand.
func FromFS(name, prefix string, files fs.FS) *IconSet {
	return FromLookup(name, prefix, func(key string) (string, bool) {
		path := key + ".svg"
		if files == nil || !fs.ValidPath(path) {
			return "", false
		}
		data, err := fs.ReadFile(files, path)
		return string(data), err == nil && utf8.Valid(data)
	})
}

// Class sets the default class for the set.
func (s IconSet) Class(class string) *IconSet {
	s.class = class
	return &s
}

// Attributes sets the default attribute bag for the set.
func (s IconSet) Attributes(attrs Attributes) *IconSet {
	s.attrs = attrs
	return &s
}

// Fallback sets an unprefixed fallback name. An empty string clears it.
func (s IconSet) Fallback(name string) *IconSet {
	s.fallback = name
	return &s
}

// Notice appends a license notice.
func (s IconSet) Notice(notice Notice) *IconSet {
	s.notices = append(slices.Clone(s.notices), notice)
	return &s
}

// Source records the provenance of the icon artwork.
func (s IconSet) Source(source string) *IconSet {
	s.source = source
	return &s
}

// Name returns the set's configuration key.
func (s *IconSet) Name() string { return s.name }

// Prefix returns the set's render name prefix.
func (s *IconSet) Prefix() string { return s.prefix }

// Provenance returns the recorded upstream source and version.
func (s *IconSet) Provenance() string { return s.source }

// Keys lists static lookup keys in sorted order. Callback and filesystem sets do not enumerate.
func (s *IconSet) Keys() []string { return slices.Clone(s.keys) }

// Notices lists this set's license notices.
func (s *IconSet) Notices() []Notice { return slices.Clone(s.notices) }

// Builder configures an icon registry.
type Builder struct {
	sets            []*IconSet
	class, fallback string
	attrs           Attributes
}

// NewBuilder starts a registry configuration.
func NewBuilder() *Builder { return &Builder{} }

// Set adds one icon set.
func (b *Builder) Set(set *IconSet) *Builder { return b.Sets(set) }

// Sets adds icon sets in registration order.
func (b *Builder) Sets(sets ...*IconSet) *Builder {
	b.sets = append(b.sets, sets...)
	return b
}

// Class sets the global default class.
func (b *Builder) Class(class string) *Builder {
	b.class = class
	return b
}

// Attributes sets the global default attribute bag.
func (b *Builder) Attributes(attrs Attributes) *Builder {
	b.attrs = attrs
	return b
}

// Fallback sets the global fallback name, including its set prefix when needed.
// An empty string or "0" disables it, as in PHP.
func (b *Builder) Fallback(name string) *Builder {
	if name == "0" {
		name = ""
	}
	b.fallback = name
	return b
}

// Build validates set identities and exact fallback targets (including their
// SVG markup), then snapshots the configuration. Equivalent to configuring
// Blade Icons' Factory.
func (b *Builder) Build() (*Icons, error) {
	r := &Icons{class: b.class, attrs: b.attrs, fallback: b.fallback, byPrefix: make(map[string]*IconSet)}
	byName := make(map[string]bool)
	for _, set := range b.sets {
		if set == nil {
			return nil, fmt.Errorf("%w: nil icon set", ErrInvalidName)
		}
		if !validPart(set.name) || set.prefix != "" && !validPart(set.prefix) {
			return nil, fmt.Errorf("%w: set %q with prefix %q", ErrInvalidName, set.name, set.prefix)
		}
		if byName[set.name] || r.byPrefix[set.prefix] != nil {
			return nil, fmt.Errorf("%w: %q (%q)", ErrDuplicateSet, set.name, set.prefix)
		}
		if set.lookup == nil {
			return nil, fmt.Errorf("%w: set %q has no lookup", ErrInvalidName, set.name)
		}
		if set.fallback != "" {
			if err := validateLookup(set.fallback); err != nil {
				return nil, fmt.Errorf("%w: set %q: %w", ErrUnknownFallback, set.name, err)
			}
			contents, ok := set.get(set.fallback)
			if !ok {
				return nil, fmt.Errorf("%w: %q in set %q", ErrUnknownFallback, set.fallback, set.name)
			}
			if len(svgOpenings(cleanSVG(contents))) == 0 {
				return nil, fmt.Errorf("%w: fallback %q in set %q", ErrInvalidSVG, set.fallback, set.name)
			}
		}
		snapshot := *set
		byName[set.name] = true
		r.sets = append(r.sets, &snapshot)
		r.byPrefix[set.prefix] = &snapshot
		if len(set.prefix) > r.maxPrefixLen {
			r.maxPrefixLen = len(set.prefix)
		}
		if set.name == "default" {
			r.defaultSet = &snapshot
		}
	}
	if r.fallback != "" {
		if err := validateLookup(r.fallback); err != nil {
			return nil, fmt.Errorf("%w: %q", ErrUnknownFallback, r.fallback)
		}
		set, icon := r.resolve(r.fallback)
		if set == nil || validateLookup(icon) != nil {
			return nil, fmt.Errorf("%w: %q", ErrUnknownFallback, r.fallback)
		}
		contents, ok := set.get(icon)
		if !ok {
			return nil, fmt.Errorf("%w: %q", ErrUnknownFallback, r.fallback)
		}
		if len(svgOpenings(cleanSVG(contents))) == 0 {
			return nil, fmt.Errorf("%w: fallback %q", ErrInvalidSVG, r.fallback)
		}
	}
	return r, nil
}

// Icons is a configured renderer, equivalent to Blade Icons' Factory.
type Icons struct {
	sets            []*IconSet
	byPrefix        map[string]*IconSet
	maxPrefixLen    int
	defaultSet      *IconSet
	class, fallback string
	attrs           Attributes
}

// SVG resolves and prepares an icon with per-call class and attributes,
// equivalent to PHP's Factory::svg($name, $class, $attributes).
func (r *Icons) SVG(name, class string, attrs Attributes) (*SVG, error) {
	if err := validateLookup(name); err != nil {
		return nil, err
	}
	set, icon := r.resolve(name)
	if set != nil {
		if err := validateLookup(icon); err != nil {
			return nil, err
		}
		if contents, ok := set.get(icon); ok {
			return r.prepare(set, icon, contents, class, attrs)
		}
		if set.fallback != "" {
			if contents, ok := set.get(set.fallback); ok {
				return r.prepare(set, set.fallback, contents, class, attrs)
			}
		}
	}
	if r.fallback != "" {
		set, icon := r.resolve(r.fallback)
		if set != nil {
			if contents, ok := set.get(icon); ok {
				return r.prepare(set, icon, contents, class, attrs)
			}
		}
	}
	return nil, fmt.Errorf("%w: %q", ErrNotFound, name)
}

// SVGExact prepares an icon within a specified prefix, skipping fallbacks.
func (r *Icons) SVGExact(prefix, icon, class string, attrs Attributes) (*SVG, error) {
	if set := r.byPrefix[prefix]; set != nil {
		if err := validateLookup(icon); err != nil {
			return nil, err
		}
		if contents, ok := set.get(icon); ok {
			return r.prepare(set, icon, contents, class, attrs)
		}
	}
	return nil, fmt.Errorf("%w: %q", ErrNotFound, prefix+"-"+icon)
}

// SVGWith prepares an icon with per-call attributes.
func (r *Icons) SVGWith(name string, attrs Attributes) (*SVG, error) { return r.SVG(name, "", attrs) }

// Icon prepares an icon without per-call class or attributes.
func (r *Icons) Icon(name string) (*SVG, error) { return r.SVGWith(name, Attributes{}) }

// Has reports exact membership, excluding fallback results.
func (r *Icons) Has(name string) bool {
	if validateLookup(name) != nil {
		return false
	}
	set, icon := r.resolve(name)
	if set == nil || validateLookup(icon) != nil {
		return false
	}
	_, ok := set.get(icon)
	return ok
}

// Sets lists registered sets in registration order.
func (r *Icons) Sets() []*IconSet {
	result := make([]*IconSet, 0, len(r.sets))
	for _, set := range r.sets {
		snapshot := *set
		result = append(result, &snapshot)
	}
	return result
}

// Names lists the static lookup keys for prefix.
func (r *Icons) Names(prefix string) []string {
	if set := r.byPrefix[prefix]; set != nil {
		return set.Keys()
	}
	return nil
}

// Notices lists distinct license notices in first occurrence order.
func (r *Icons) Notices() []Notice {
	var result []Notice
	seen := make(map[Notice]bool)
	for _, set := range r.sets {
		for _, notice := range set.notices {
			if !seen[notice] {
				result = append(result, notice)
				seen[notice] = true
			}
		}
	}
	return result
}

func (r *Icons) resolve(name string) (*IconSet, string) {
	if r.maxPrefixLen > 0 {
		limit := len(name) - 2
		if r.maxPrefixLen < limit {
			limit = r.maxPrefixLen
		}
		for i := limit; i >= 1; i-- {
			if name[i] == '-' {
				if set := r.byPrefix[name[:i]]; set != nil {
					return set, name[i+1:]
				}
			}
		}
	}
	if name != "" {
		if set := r.byPrefix[name]; set != nil {
			return set, name
		}
	}
	return r.defaultSet, name
}

func (r *Icons) prepare(set *IconSet, name, contents, class string, attrs Attributes) (*SVG, error) {
	if _, ok := attrs.Get("class"); !ok {
		combined := trimPHP(trimPHP(r.class+" "+set.class) + " " + class)
		if combined != "" && combined != "0" {
			attrs = attrs.Set("class", combined)
		}
	}
	merged := Attributes{entries: make([]attribute, 0, len(r.attrs.entries)+len(set.attrs.entries)+len(attrs.entries))}
	for _, bag := range [...]Attributes{r.attrs, set.attrs, attrs} {
		for _, entry := range bag.entries {
			merged.insert(entry)
		}
	}
	return newSVG(name, cleanSVG(contents), merged)
}

func validPart(part string) bool {
	if part == "" {
		return false
	}
	for i := 0; i < len(part); i++ {
		c := part[i]
		if !nameHead(c) && !digit(c) && c != '-' {
			return false
		}
	}
	return true
}

func validateLookup(name string) error {
	for part := range strings.SplitSeq(name, ".") {
		if !validPart(part) {
			return fmt.Errorf("%w: %q", ErrInvalidName, name)
		}
	}
	return nil
}

func (s *IconSet) get(name string) (string, bool) {
	return s.lookup(strings.ReplaceAll(name, ".", "/"))
}
