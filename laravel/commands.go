package laravel

import (
	"context"
	"strings"

	icons "github.com/bowerbird-si/goblade-icons"
	framework "go.laravel.com"
	"go.laravel.com/console"
)

type listCommand struct{ registry *icons.Icons }

func (listCommand) Name() string        { return "icons:list" }
func (listCommand) Description() string { return "List registered static icon names" }
func (cmd listCommand) Run(_ context.Context, c *console.Console) error {
	seen := make(map[string]bool)
	for _, set := range cmd.registry.Sets() {
		prefix := set.Prefix()
		if prefix != "" {
			prefix += "-"
		}
		for _, name := range set.Keys() {
			full := prefix + strings.ReplaceAll(name, "/", ".")
			if seen[full] || !cmd.registry.Has(full) {
				continue
			}
			seen[full] = true
			c.Line(full)
		}
	}
	return nil
}

type licensesCommand struct{ registry *icons.Icons }

func (licensesCommand) Name() string        { return "icons:licenses" }
func (licensesCommand) Description() string { return "Print icon set license notices" }
func (cmd licensesCommand) Run(_ context.Context, c *console.Console) error {
	for _, notice := range cmd.registry.Notices() {
		c.Linef("%s (%s)", notice.Title, notice.SPDX)
		c.Line(strings.TrimSuffix(notice.Text, "\n"))
	}
	return nil
}

type checkCommand struct{ registry *icons.Icons }

func (checkCommand) Name() string        { return "icons:check" }
func (checkCommand) Description() string { return "Check that each icon is registered" }
func (checkCommand) Arguments() []framework.Argument {
	return []framework.Argument{{Name: "name", Description: "Icon name", Required: true, Many: true}}
}
func (cmd checkCommand) Run(_ context.Context, c *console.Console) error {
	missing := false
	for _, name := range c.Args {
		if !cmd.registry.Has(name) {
			c.Linef("Icon %q not found", name)
			missing = true
		}
	}
	if missing {
		return &console.ExitError{Code: 1}
	}
	return nil
}
