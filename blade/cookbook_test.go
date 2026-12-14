package blade_test

import "testing"

func TestAccessibleButtonAndDynamicIcon(t *testing.T) {
	checkHTML(t, demo(t),
		`<button aria-label="Save"><x-icon :name="iconName" aria-hidden="true" focusable="false" class="size-4" /></button>`,
		map[string]any{"iconName": "demo-dot"},
		`<button aria-label="Save"><svg aria-hidden="true" focusable="false" class="global set size-4"><path/></svg></button>`)
}
