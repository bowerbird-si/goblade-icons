// Package blade installs Blade Icons helpers and components in Goblade.
package blade

import (
	"fmt"
	"reflect"

	"github.com/bowerbird-si/goblade"
	icons "github.com/bowerbird-si/goblade-icons"
)

type settings struct {
	setComponents bool
	iconComponent string
}

// Option configures the registered component tags.
type Option func(*settings)

// WithSetComponents enables or disables prefix components.
func WithSetComponents(enabled bool) Option {
	return func(s *settings) { s.setComponents = enabled }
}

// WithIconComponent sets the generic component alias without its x- prefix.
func WithIconComponent(alias string) Option {
	return func(s *settings) { s.iconComponent = alias }
}

// WithoutIconComponent disables the generic component.
func WithoutIconComponent() Option { return WithIconComponent("") }

// Extensions registers svg(), @svg, <x-icon> and the registry's prefix components.
func Extensions(reg *icons.Icons, opts ...Option) []goblade.Option {
	s := settings{setComponents: true, iconComponent: "icon"}
	for _, opt := range opts {
		if opt != nil {
			opt(&s)
		}
	}
	extensions := []goblade.Option{
		goblade.WithShare("svg", func(args ...any) (goblade.HTML, error) {
			return render(reg, args, nil)
		}),
		goblade.WithDirectiveFunc("svg", func(dc *goblade.DirectiveContext) (goblade.HTML, error) {
			args := make([]any, len(dc.Args))
			for i, arg := range dc.Args {
				args[i] = arg.Value
			}
			return render(reg, args, dc)
		}),
	}
	if s.iconComponent != "" {
		extensions = append(extensions, goblade.WithComponent(s.iconComponent, func(cx *goblade.ComponentContext) (goblade.Component, error) {
			name, ok := text(cx.Props["name"])
			if !ok {
				return nil, fmt.Errorf("%w: icon component expects a name string", goblade.ErrRender)
			}
			return &iconComponent{reg: reg, name: name}, nil
		}))
	}
	if s.setComponents {
		for _, set := range reg.Sets() {
			prefix := set.Prefix()
			if prefix == "" {
				continue
			}
			extensions = append(extensions, goblade.WithComponentPrefix(prefix, func(cx *goblade.ComponentContext) (goblade.HTML, error) {
				class, attrs, err := componentArguments(cx.Attributes)
				if err != nil {
					return goblade.HTML{}, err
				}
				// Goblade supplies the suffix as Name to prefix handlers.
				return html(reg.SVGExact(prefix, cx.Name, class, attrs))
			}))
		}
	}
	return extensions
}

func render(reg *icons.Icons, args []any, dc *goblade.DirectiveContext) (goblade.HTML, error) {
	if len(args) == 0 || len(args) > 3 {
		return goblade.HTML{}, fmt.Errorf("%w: svg expects a name, optional class and optional attributes", goblade.ErrRender)
	}
	name, ok := text(args[0])
	if !ok {
		return goblade.HTML{}, fmt.Errorf("%w: svg expects an icon name string", goblade.ErrRender)
	}
	switch len(args) {
	case 1:
		return html(reg.Icon(name))
	case 2:
		if class, ok := text(args[1]); ok {
			return html(reg.SVG(name, class, icons.Attributes{}))
		}
		attrs, err := attributesFrom(args, 1, dc)
		if err != nil {
			return goblade.HTML{}, err
		}
		return html(reg.SVGWith(name, attrs))
	default:
		class, ok := text(args[1])
		if !ok {
			return goblade.HTML{}, fmt.Errorf("%w: svg expects a class string", goblade.ErrRender)
		}
		attrs, err := attributesFrom(args, 2, dc)
		if err != nil {
			return goblade.HTML{}, err
		}
		return html(reg.SVG(name, class, attrs))
	}
}

func html(svg *icons.SVG, err error) (goblade.HTML, error) {
	if err != nil {
		return goblade.HTML{}, fmt.Errorf("%w: %w", goblade.ErrRender, err)
	}
	return goblade.TrustedHTML(svg.ToHTML()), nil
}

type iconComponent struct {
	reg  *icons.Icons
	name string
	bag  goblade.AttributeBag
}

func (*iconComponent) ShouldRender() bool                        { return true }
func (*iconComponent) Props() []string                           { return []string{"name"} }
func (*iconComponent) Template() string                          { return "{{ component.IconHTML() }}" }
func (c *iconComponent) WithAttributes(bag goblade.AttributeBag) { c.bag = bag }
func (c *iconComponent) IconHTML() (goblade.HTML, error) {
	class, attrs, err := componentArguments(c.bag)
	if err != nil {
		return goblade.HTML{}, err
	}
	return html(c.reg.SVG(c.name, class, attrs))
}

func componentArguments(bag goblade.AttributeBag) (string, icons.Attributes, error) {
	all := bag.All()
	if len(all) > maxEntries {
		return "", icons.Attributes{}, tooManyAttributes()
	}
	var attrs icons.Attributes
	var class string
	for _, entry := range all {
		value, err := scalar(entry.Name, entry.Value)
		if err != nil {
			return "", icons.Attributes{}, err
		}
		if entry.Name == "class" {
			class = value.String()
		} else {
			attrs = attrs.SetValue(entry.Name, value)
		}
	}
	return class, attrs, nil
}

func text(value any) (string, bool) {
	switch v := value.(type) {
	case string:
		return v, true
	case goblade.HTML:
		return v.String(), true
	case goblade.StringableAttribute:
		return string(v), true
	case goblade.EscapableAttribute:
		return v.Text, true
	default:
		if rv := reflect.ValueOf(value); rv.IsValid() && rv.Kind() == reflect.String {
			return rv.String(), true
		}
		return "", false
	}
}
