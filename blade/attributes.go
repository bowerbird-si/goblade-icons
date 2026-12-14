package blade

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"

	"github.com/bowerbird-si/goblade"
	icons "github.com/bowerbird-si/goblade-icons"
)

const maxEntries = 256

func attributesFrom(args []any, index int, dc *goblade.DirectiveContext) (icons.Attributes, error) {
	entries, err := entriesFrom(args[index], index, dc)
	if err != nil {
		return icons.Attributes{}, err
	}
	var bag icons.Attributes
	for _, entry := range entries {
		key, integer, err := entryKey(entry.Key)
		if err != nil {
			return icons.Attributes{}, err
		}
		value, err := scalar(key, entry.Value)
		if err != nil {
			return icons.Attributes{}, err
		}
		if integer {
			if v := reflect.ValueOf(entry.Value); v.Kind() == reflect.Bool {
				return icons.Attributes{}, fmt.Errorf("%w: a bare attribute must have a name", goblade.ErrRender)
			}
			bag = bag.Flag(value.String())
		} else {
			bag = bag.SetValue(key, value)
		}
	}
	return bag, nil
}

func entryKey(value any) (string, bool, error) {
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.String:
		key := v.String()
		number, err := strconv.ParseInt(key, 10, 64)
		return key, err == nil && strconv.FormatInt(number, 10) == key, nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10), true, nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.FormatUint(v.Uint(), 10), true, nil
	default:
		return "", false, fmt.Errorf("%w: invalid SVG attribute key (%T)", goblade.ErrRender, value)
	}
}

func scalar(key string, value any) (icons.AttrValue, error) {
	if text, ok := text(value); ok {
		return icons.Text(text), nil
	}
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.String:
		return icons.Text(v.String()), nil
	case reflect.Bool:
		return icons.Bool(v.Bool()), nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return icons.Text(strconv.FormatInt(v.Int(), 10)), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return icons.Text(strconv.FormatUint(v.Uint(), 10)), nil
	case reflect.Float32, reflect.Float64:
		return icons.Text(strconv.FormatFloat(v.Float(), 'g', -1, v.Type().Bits())), nil
	default:
		return icons.AttrValue{}, fmt.Errorf("%w: invalid value for attribute %q (%T)", goblade.ErrRender, key, value)
	}
}

func entriesFrom(arg any, index int, dc *goblade.DirectiveContext) ([]goblade.OrderedEntry, error) {
	if rows, ok := arg.([]goblade.OrderedEntry); ok {
		if len(rows) > maxEntries {
			return nil, tooManyAttributes()
		}
		return rows, nil
	}
	v := reflect.ValueOf(arg)
	if at, size, ok := orderedAccessor(v); ok {
		if size > maxEntries {
			return nil, tooManyAttributes()
		}
		if dc != nil {
			return dc.Entries(index)
		}
		entries := make([]goblade.OrderedEntry, size)
		for i := range entries {
			pair := at.Call([]reflect.Value{reflect.ValueOf(i)})
			entries[i] = goblade.OrderedEntry{Key: unwrap(pair[0]), Value: unwrap(pair[1])}
		}
		return entries, nil
	}
	if v.Kind() == reflect.Slice || v.Kind() == reflect.Array {
		if v.Kind() == reflect.Slice && v.Type().Elem().Kind() == reflect.Uint8 {
			return nil, fmt.Errorf("%w: svg expects an attribute map or list (%T)", goblade.ErrRender, arg)
		}
		if v.Len() > maxEntries {
			return nil, tooManyAttributes()
		}
		entries := make([]goblade.OrderedEntry, v.Len())
		for i := range entries {
			entries[i] = goblade.OrderedEntry{Key: i, Value: v.Index(i).Interface()}
		}
		return entries, nil
	}
	if v.Kind() != reflect.Map || v.IsNil() {
		return nil, fmt.Errorf("%w: svg expects an attribute map or list (%T)", goblade.ErrRender, arg)
	}
	if v.Len() > maxEntries {
		return nil, tooManyAttributes()
	}
	byLabel := make(map[string]goblade.OrderedEntry, v.Len())
	iter := v.MapRange()
	for iter.Next() {
		key := iter.Key().Interface()
		label, _, err := entryKey(key)
		if err != nil {
			return nil, err
		}
		if _, exists := byLabel[label]; exists {
			return nil, fmt.Errorf("%w: duplicate SVG attribute key %q", goblade.ErrRender, label)
		}
		byLabel[label] = goblade.OrderedEntry{Key: key, Value: iter.Value().Interface()}
	}
	entries := make([]goblade.OrderedEntry, 0, len(byLabel))
	for _, label := range slices.Sorted(maps.Keys(byLabel)) {
		entries = append(entries, byLabel[label])
	}
	return entries, nil
}

func tooManyAttributes() error {
	return fmt.Errorf("%w: svg accepts at most %d attributes", goblade.ErrRender, maxEntries)
}

// Goblade v0.8.0 exposes ordered literals to directive callbacks with Entries.
// Shared helpers receive the same internal collection as any. Restrict the
// bridge to the engine's exact return type so application methods are never called.
func orderedAccessor(v reflect.Value) (reflect.Value, int, bool) {
	if !v.IsValid() {
		return reflect.Value{}, 0, false
	}
	t := v.Type()
	if t.Kind() == reflect.Pointer {
		if v.IsNil() {
			return reflect.Value{}, 0, false
		}
		t = t.Elem()
	}
	const pkg = "github.com/bowerbird-si/goblade/internal/value"
	if t.PkgPath() != pkg && t.PkgPath() != "github.com/bowerbird-si/goblade/internal/eval" {
		return reflect.Value{}, 0, false
	}
	at := v.MethodByName("At")
	length, ok := v.Interface().(interface{ Len() int })
	if !ok || !at.IsValid() {
		return reflect.Value{}, 0, false
	}
	method := at.Type()
	if method.NumIn() != 1 || method.In(0) != reflect.TypeFor[int]() || method.NumOut() != 2 {
		return reflect.Value{}, 0, false
	}
	for i := range 2 {
		if result := method.Out(i); result.PkgPath() != pkg || result.Name() != "Value" {
			return reflect.Value{}, 0, false
		}
	}
	return at, length.Len(), true
}

func unwrap(v reflect.Value) any { return v.Interface().(interface{ Unwrap() any }).Unwrap() }
