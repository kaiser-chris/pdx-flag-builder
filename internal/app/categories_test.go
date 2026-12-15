package app

import "testing"

// TestCategoryName names a category the way its words read, whatever the
// files call it, and names the empty choice for every category.
func TestCategoryName(t *testing.T) {
	for category, want := range map[string]string{
		"":                  labelAllCategories,
		"animals":           "Animals",
		"crosses_and_knots": "Crosses And Knots",
		"chinese_seal":      "Chinese Seal",
		"my__mod_symbols":   "My Mod Symbols",
		"écu":               "Écu",
	} {
		if got := categoryName(category); got != want {
			t.Errorf("categoryName(%q) = %q, want %q", category, got, want)
		}
	}
}
