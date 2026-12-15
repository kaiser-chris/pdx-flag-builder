package app

import (
	"slices"
	"strings"

	"github.com/AllenDang/cimgui-go/imgui"

	"github.com/kaiser-chris/pdx-flag-builder-go/internal/database"
	"github.com/kaiser-chris/pdx-flag-builder-go/internal/gui"
)

// Labels of the category filter.
const (
	labelCategory = "Category"

	// labelAllCategories is the filter's first choice, which filters nothing.
	labelAllCategories = "All Categories"

	// labelNoCategory is the choice of the textures the files give no
	// category.
	labelNoCategory = "No Category"
)

// noCategory is the choice of the textures without a category. No file can
// name a category this way, so it is never one of theirs.
const noCategory = "\x00none"

// categoryName is how the filter names a category the files give: the words
// of crosses_and_knots each with a capital, Crosses And Knots. The categories
// are whatever the files name, a mod's own included, so there is no list of
// names to look them up in.
func categoryName(category string) string {
	switch category {
	case "":
		return labelAllCategories
	case noCategory:
		return labelNoCategory
	}

	words := strings.Fields(strings.ReplaceAll(category, "_", " "))

	for index, word := range words {
		first := []rune(word)
		words[index] = strings.ToUpper(string(first[0])) + string(first[1:])
	}

	return strings.Join(words, " ")
}

// categoryFilter offers the categories the emblems are listed under, for a set
// of folders that has any, which is one of Crusader Kings 3: every category,
// one of them, or, when the list holds any, the textures without one. Empty is
// every category. It reports whether the choice changed.
//
// uncategorized says the list holds textures without a category. A choice no
// longer on offer, as after the folders changed, is dropped, so that the list
// does not stay narrowed down to nothing.
func (a *App) categoryFilter(id string, category *string, uncategorized bool) bool {
	categories := a.state.library.emblemCategories

	choices := []string{""}
	if len(categories) > 0 && uncategorized {
		choices = append(choices, noCategory)
	}

	choices = append(choices, categories...)

	changed := false

	if !slices.Contains(choices, *category) {
		*category = ""
		changed = true
	}

	if len(categories) == 0 {
		return changed
	}

	imgui.PushIDStr(id)
	defer imgui.PopID()

	if gui.BeginCombo(labelCategory, categoryName(*category)) {
		for _, choice := range choices {
			if gui.Selectable(categoryName(choice), choice == *category, 0) && choice != *category {
				*category = choice
				changed = true
			}
		}

		imgui.EndCombo()
	}

	return changed
}

// inCategory reports whether a texture is listed under a choice of the
// filter: every texture is under every category, and those the files give
// none under no category. Only colored emblems have one.
func inCategory(texture *database.Texture, category string) bool {
	switch category {
	case "":
		return true
	case noCategory:
		return texture.Category == ""
	}

	return texture.Category == category
}
