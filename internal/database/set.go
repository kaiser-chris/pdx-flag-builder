package database

import (
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/kaiser-chris/pdx-flag-builder-go/internal/pdx"
)

// Set is every configured folder that has been read, in the order they were
// configured.
//
// Lookups run from the back, so a mod listed after the base game overrides it.
// That is the same precedence the games apply when they load a mod.
type Set []*Database

// Flag finds a coat of arms by name.
func (s Set) Flag(name string) (*pdx.Flag, bool) {
	for index := len(s) - 1; index >= 0; index-- {
		database := s[index]

		for flag := range database.Flags {
			if database.Flags[flag].Name == name {
				return &database.Flags[flag], true
			}
		}
	}

	return nil, false
}

// Texture finds a texture by file name.
func (s Set) Texture(name string) (Texture, bool) {
	for index := len(s) - 1; index >= 0; index-- {
		database := s[index]

		for _, texture := range database.Textures {
			if strings.EqualFold(texture.Name, name) {
				return categorized(texture, s.emblemCategories()), true
			}
		}
	}

	return Texture{}, false
}

// GameArt finds a piece of the games' own interface artwork by file name,
// such as the shading drawn over a flag or the cloth it is hung on.
func (s Set) GameArt(name string) (string, bool) {
	for index := len(s) - 1; index >= 0; index-- {
		for candidate, path := range s[index].GameArt {
			if strings.EqualFold(candidate, name) {
				return path, true
			}
		}
	}

	return "", false
}

// Game is the game the folders are for.
//
// Europa Universalis 5 and Crusader Kings 3 are told by folders and files
// only they have, while Victoria 3 is what a folder with a common or a gfx
// folder and no such sign is taken for. So the first folder of one of the two
// decides, and a mod that gives no sign of its game, and so reads as Victoria
// 3, does not outweigh the game it is listed with. Unknown for a set none of
// whose folders say.
func (s Set) Game() Game {
	game := GameUnknown

	for _, database := range s {
		switch database.Game {
		case GameEuropaUniversalis5, GameCrusaderKings3:
			return database.Game

		case GameVictoria3:
			game = GameVictoria3
		}
	}

	return game
}

// Palette merges the named colours of every folder.
func (s Set) Palette() pdx.Palette {
	merged := pdx.Palette{}

	for _, database := range s {
		for name, color := range database.Palette {
			merged[name] = color
		}
	}

	return merged
}

// Flags returns every coat of arms, sorted by name.
func (s Set) Flags() []pdx.Flag {
	var flags []pdx.Flag

	for _, database := range s {
		flags = append(flags, database.Flags...)
	}

	sort.Slice(flags, func(first, second int) bool {
		if flags[first].Name == flags[second].Name {
			return flags[first].Origin.Database < flags[second].Origin.Database
		}

		return flags[first].Name < flags[second].Name
	})

	return flags
}

// Textures returns every texture, sorted by name.
func (s Set) Textures() []Texture {
	var textures []Texture

	for _, database := range s {
		textures = append(textures, database.Textures...)
	}

	// An emblem is listed under the category the folders on top give it,
	// whichever folder its picture is in.
	categories := s.emblemCategories()

	for index := range textures {
		textures[index] = categorized(textures[index], categories)
	}

	sort.Slice(textures, func(first, second int) bool {
		if textures[first].Name == textures[second].Name {
			return textures[first].Database < textures[second].Database
		}

		return textures[first].Name < textures[second].Name
	})

	return textures
}

// emblemCategories are the categories of the emblems as the last folder that
// has any reads them. A folder is read with those before it underneath, so its
// categories are already those of the whole stack, a mod's hiding an emblem of
// the game included.
func (s Set) emblemCategories() map[string]string {
	for index := len(s) - 1; index >= 0; index-- {
		if s[index].EmblemCategories != nil {
			return s[index].EmblemCategories
		}
	}

	return nil
}

// EmblemCategories are the categories the emblems are listed under, once
// each, sorted. None for a game whose folders give none, which is every
// game but Crusader Kings 3.
func (s Set) EmblemCategories() []string {
	unique := map[string]bool{}

	for _, category := range s.emblemCategories() {
		unique[category] = true
	}

	return slices.Sorted(maps.Keys(unique))
}

// FlagCount is how many coats of arms were read in total.
func (s Set) FlagCount() int {
	total := 0
	for _, database := range s {
		total += len(database.Flags)
	}

	return total
}

// TextureCount is how many textures were found in total.
func (s Set) TextureCount() int {
	total := 0
	for _, database := range s {
		total += len(database.Textures)
	}

	return total
}

// categorized gives a colored emblem the category it is listed under. The
// category is not the folder's to say on its own: a mod loaded on top of the
// folder the picture is in can move it to another, or hide it.
func categorized(texture Texture, categories map[string]string) Texture {
	if texture.Kind == ColoredEmblemTexture {
		texture.Category = categories[texture.Name]
	}

	return texture
}
