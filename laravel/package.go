// Package laravel installs an icon registry and console commands in Laravel for Go.
package laravel

import (
	"context"
	"fmt"
	"io/fs"
	"maps"
	"slices"

	icons "github.com/bowerbird-si/goblade-icons"
	"github.com/bowerbird-si/goblade-icons/blade"
	gobladeLaravel "github.com/bowerbird-si/goblade/laravel"
	framework "go.laravel.com"
)

// SetConfig replaces selected defaults on a set. A set fallback can be cleared
// by supplying HasFallback with an empty Fallback.
type SetConfig struct {
	Class         string
	HasClass      bool
	Attributes    icons.Attributes
	HasAttributes bool
	Fallback      string
	HasFallback   bool
}

// Config supplies registry defaults, per-set overrides and Blade options.
// A nonempty Class or Fallback takes precedence over the environment. Use the
// corresponding Has field to explicitly supply an empty value.
type Config struct {
	Class       string
	HasClass    bool
	Attributes  icons.Attributes
	Fallback    string
	HasFallback bool
	Sets        map[string]SetConfig
	Components  []blade.Option
}

type registration struct {
	sets         []*icons.IconSet
	config       Config
	bladeOptions []gobladeLaravel.Option
	installBlade bool
	extraConfig  bool
}

// Package registers the icon service and console commands.
func Package(sets []*icons.IconSet, cfg ...Config) framework.Package {
	return prepare(sets, cfg)
}

// PackageWithBlade registers the icon service and installs Goblade with the
// same registry. Use it as the app's Goblade package when using env defaults.
func PackageWithBlade(sets []*icons.IconSet, cfg Config, opts ...gobladeLaravel.Option) framework.Package {
	p := prepare(sets, []Config{cfg})
	p.installBlade = true
	p.bladeOptions = slices.Clone(opts)
	return p
}

func prepare(sets []*icons.IconSet, cfg []Config) registration {
	p := registration{sets: make([]*icons.IconSet, len(sets)), extraConfig: len(cfg) > 1}
	for i, set := range sets {
		if set != nil {
			copy := *set
			p.sets[i] = &copy
		}
	}
	if len(cfg) > 0 {
		p.config = cfg[0]
		p.config.Sets = maps.Clone(p.config.Sets)
		p.config.Components = slices.Clone(p.config.Components)
	}
	return p
}

func (p registration) Register(app *framework.Registrar) error {
	if p.extraConfig {
		return fmt.Errorf("icons: Package accepts at most one Config")
	}
	cfg := p.config
	if cfg.Class == "" && !cfg.HasClass {
		cfg.Class = app.Env().String("ICONS_CLASS", "")
	}
	if cfg.Fallback == "" && !cfg.HasFallback {
		cfg.Fallback = app.Env().String("ICONS_FALLBACK", "")
	}
	builder := icons.NewBuilder().Class(cfg.Class).Attributes(cfg.Attributes).Fallback(cfg.Fallback)
	for _, set := range p.sets {
		if set != nil {
			if override, ok := cfg.Sets[set.Name()]; ok {
				if override.HasClass || override.Class != "" {
					set = set.Class(override.Class)
				}
				if override.HasAttributes {
					set = set.Attributes(override.Attributes)
				}
				if override.HasFallback || override.Fallback != "" {
					set = set.Fallback(override.Fallback)
				}
			}
		}
		builder.Set(set)
	}
	registry, err := builder.Build()
	if err != nil {
		return err
	}
	app.Services(registry)
	app.Commands(listCommand{registry}, licensesCommand{registry}, checkCommand{registry})
	if p.installBlade {
		opts := append(slices.Clone(p.bladeOptions), BladeOption(registry, cfg.Components...))
		return gobladeLaravel.Package(opts...).Register(app)
	}
	return nil
}

// FromContext resolves the icon registry from the current Laravel application.
func FromContext(ctx context.Context) (reg *icons.Icons, err error) {
	defer func() {
		if recover() != nil {
			err = fmt.Errorf("icons: no icon registry in the Laravel context")
		}
	}()
	return framework.ServicesOf[*icons.Icons](ctx), nil
}

// BladeOption installs icon extensions on a Goblade package with an existing registry.
func BladeOption(reg *icons.Icons, opts ...blade.Option) gobladeLaravel.Option {
	return gobladeLaravel.WithExtensions(blade.Extensions(reg, opts...)...)
}

// EmbeddedSet uses an embedded directory of application-owned SVGs.
func EmbeddedSet(name, prefix string, files fs.FS) *icons.IconSet {
	return icons.FromFS(name, prefix, files)
}
