// Package database reads the coats of arms, colours and textures of a
// configured game or mod folder.
//
// The files themselves are read by the pdx-parser-go library, which knows
// where the games keep them, how a game and its mods are combined, and how to
// read what is in them. What this package adds is the editor's view of it: one
// database per configured folder, so that the interface can show which folder
// every flag and every texture came from, and edit the one the user picked.
//
// A folder is read with the folders configured before it underneath it, the
// way the games load a mod on top of the game, and only what the folder
// itself defines is kept. A mod that changes a flag of the game therefore
// shows the flag as the game will draw it, while the game's own version stays
// listed under the game.
//
// Everything here is plain file reading with no graphics involved, so it can
// run off the interface goroutine while the application stays responsive.
package database

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/kaiser-chris/pdx-parser-go/coatofarms"
	"github.com/kaiser-chris/pdx-parser-go/crusaderkings3"
	definitions "github.com/kaiser-chris/pdx-parser-go/database"
	"github.com/kaiser-chris/pdx-parser-go/europauniversalis5"
	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/report"
	"github.com/kaiser-chris/pdx-parser-go/script"
	"github.com/kaiser-chris/pdx-parser-go/victoria3"

	"github.com/kaiser-chris/pdx-flag-builder-go/internal/pdx"
)

// Game is the folder layout a database follows.
type Game uint8

const (
	GameUnknown Game = iota
	GameVictoria3
	GameEuropaUniversalis5
	GameCrusaderKings3
)

func (g Game) String() string {
	switch g {
	case GameVictoria3:
		return "Victoria 3"
	case GameEuropaUniversalis5:
		return "Europa Universalis 5"
	case GameCrusaderKings3:
		return "Crusader Kings 3"
	}

	return "Unknown"
}

// Folders that tell the two games apart.
const (
	folderCommon = "common"
	folderGfx    = "gfx"
)

// europaRoots are the three folders Europa Universalis 5 splits its data over.
var europaRoots = []string{"main_menu", "loading_screen", "in_game"}

// crusaderFolders are folders only Crusader Kings 3 has: what its map is
// divided into, and the families that hold it. A mod of the game that has
// neither is still told by crusaderDescriptor.
var crusaderFolders = []string{"common/landed_titles", "common/dynasties", "common/dynasty_houses"}

// crusaderDescriptor is the file a mod of Crusader Kings 3 describes itself
// in. Victoria 3 and Europa Universalis 5 describe theirs in
// .metadata/metadata.json instead.
const crusaderDescriptor = "descriptor.mod"

// gameArtFolders are where the games keep the artwork their own interface
// draws a flag with, rather than the artwork a coat of arms is made of: the
// shading over a flag and the borders of the ranks, and the cloth a flag is
// hung on with the maps its material is drawn from.
var gameArtFolders = []folders.Folder{
	{Path: "gfx/interface/flag", Extension: ".dds"},
	{Path: "gfx/interface/coat_of_arms", Extension: ".dds"},
	{Path: "gfx/interface/component_decoration/flag_frames", Extension: ".dds"},
	{Path: "gfx/interface/component_masks", Extension: ".dds"},
	{Path: "gfx/interface/icons/realm_frames", Extension: ".dds"},
	{Path: "gfx/models/ui/flags", Extension: ".dds"},
	{Path: "gfx/models/ui/flags", Extension: ".mesh"},
}

// TextureKind is which part of a coat of arms a texture can be used for.
type TextureKind uint8

const (
	PatternTexture TextureKind = iota
	ColoredEmblemTexture
	TexturedEmblemTexture
)

func (k TextureKind) String() string {
	switch k {
	case PatternTexture:
		return "Pattern"
	case ColoredEmblemTexture:
		return "Colored Emblem"
	case TexturedEmblemTexture:
		return "Textured Emblem"
	}

	return "Unknown"
}

// textureKinds maps the kinds the library reads to the kinds here, which are
// the same three under the names the interface shows.
var textureKinds = map[coatofarms.TextureKind]TextureKind{
	coatofarms.PatternTexture:        PatternTexture,
	coatofarms.ColoredEmblemTexture:  ColoredEmblemTexture,
	coatofarms.TexturedEmblemTexture: TexturedEmblemTexture,
}

// Texture is one image a coat of arms can refer to.
type Texture struct {
	// Name is the file name, which is how script refers to it.
	Name string

	// Path is where it is on disk.
	Path string

	Kind TextureKind

	// Category is the category Crusader Kings 3's coat of arms designer
	// lists a colored emblem under, such as animals, or empty.
	Category string

	// Database is the name of the configured folder it came from.
	Database string
}

// Problem is a file that could not be read, or could only be read in part.
// Problems never stop a load; they are collected so the interface can show a
// mod author what is wrong with their files.
type Problem struct {
	Path    string
	Message string
}

func (p Problem) String() string {
	return fmt.Sprintf("%s: %s", filepath.Base(p.Path), p.Message)
}

// Folder is a configured game or mod folder to read.
type Folder struct {
	Name string
	Path string
}

// Database is everything read from one configured folder.
type Database struct {
	Name string
	Path string
	Game Game

	Flags    []pdx.Flag
	Palette  pdx.Palette
	Textures []Texture

	// GameArt is the artwork the game's own interface draws a flag with, by
	// file name. It is kept apart from the textures a coat of arms is made
	// of, which are what the texture database lists.
	GameArt map[string]string

	// Governments are the governments the folder defines, which only
	// Crusader Kings 3 draws its coats of arms by.
	Governments []Government

	// EmblemCategories are the categories Crusader Kings 3's coat of arms
	// designer lists its colored emblems under, by file name, as this folder
	// and those underneath it have them, hidden from the designer or not. An
	// emblem the files give no category has none.
	EmblemCategories map[string]string

	Problems []Problem
}

// Detect works out which game a folder belongs to from the way it is laid out.
//
// It looks where the parser library looks for the files: the folder itself,
// the game folder inside it, which is what an install folder such as
// Crusader Kings III holds its files in, and the folder above one of the
// folders that mark a root, such as a common folder picked by mistake.
func Detect(path string) Game {
	candidates := []string{path, filepath.Join(path, "game")}

	for _, marker := range folders.RootMarkers {
		if strings.EqualFold(filepath.Base(path), marker) {
			candidates = append(candidates, filepath.Dir(path))
		}
	}

	for _, candidate := range candidates {
		if game := detectAt(candidate); game != GameUnknown {
			return game
		}
	}

	return GameUnknown
}

// detectAt tells the game of a folder that holds the game files itself.
func detectAt(path string) Game {
	for _, root := range europaRoots {
		if isDirectory(filepath.Join(path, root)) {
			return GameEuropaUniversalis5
		}
	}

	for _, folder := range crusaderFolders {
		if isDirectory(filepath.Join(path, filepath.FromSlash(folder))) {
			return GameCrusaderKings3
		}
	}

	if isFile(filepath.Join(path, crusaderDescriptor)) {
		return GameCrusaderKings3
	}

	if isDirectory(filepath.Join(path, folderCommon)) || isDirectory(filepath.Join(path, folderGfx)) {
		return GameVictoria3
	}

	return GameUnknown
}

// Load reads one configured folder on its own. It fails only when the folder
// itself cannot be used; anything missing inside it is left empty, because a
// mod that only adds emblems is perfectly normal.
func Load(folder Folder) (*Database, error) {
	return load([]Folder{folder}, 0)
}

// LoadAll reads every configured folder, in order, each with the folders
// before it underneath it.
func LoadAll(configured []Folder) (Set, []Problem) {
	var (
		set      Set
		problems []Problem
	)

	for index := range configured {
		database, err := load(configured, index)
		if err != nil {
			problems = append(problems, Problem{Path: configured[index].Path, Message: err.Error()})

			continue
		}

		problems = append(problems, database.Problems...)
		set = append(set, database)
	}

	return set, problems
}

// load reads the folder at index of the configured folders, with the ones
// before it loaded underneath it.
func load(configured []Folder, index int) (*Database, error) {
	folder := configured[index]

	info, err := os.Stat(folder.Path)
	if err != nil {
		return nil, fmt.Errorf("open folder %q: %w", folder.Path, err)
	}

	if !info.IsDir() {
		return nil, fmt.Errorf("%q is not a folder", folder.Path)
	}

	sources := make([]folders.Source, 0, index+1)

	for _, earlier := range configured[:index+1] {
		if earlier.Path != "" {
			sources = append(sources, folders.Source{Name: earlier.Name, Path: earlier.Path})
		}
	}

	set := folders.Open(sources)

	database := &Database{
		Name: folder.Name,
		Path: folder.Path,
		Game: Detect(folder.Path),
	}

	// The coats of arms are read the way the game they are for reads them,
	// which for a mod that says nothing of its game is the game underneath it.
	switch readsAs(configured[:index+1]) {
	case GameCrusaderKings3:
		readCoatsOfArms(database, &crusaderkings3.LoadCoatsOfArms(set).Data,
			func(arms *crusaderkings3.CoatOfArms) *coatofarms.CoatOfArms[crusaderkings3.Instance] {
				return &arms.CoatOfArms
			})

		database.readDesigner(set)

	case GameEuropaUniversalis5:
		readCoatsOfArms(database, &europauniversalis5.LoadCoatsOfArms(set).Data,
			func(arms *europauniversalis5.CoatOfArms) *coatofarms.CoatOfArms[europauniversalis5.Instance] {
				return &arms.CoatOfArms
			})

	default:
		readCoatsOfArms(database, &victoria3.LoadCoatsOfArms(set).Data,
			func(arms *victoria3.CoatOfArms) *coatofarms.CoatOfArms[victoria3.Instance] { return &arms.CoatOfArms })
	}

	database.readGameArt(set)
	database.readGovernments(set)
	database.readProblems(set.Diagnostics)

	sort.Slice(database.Flags, func(first, second int) bool {
		return database.Flags[first].Name < database.Flags[second].Name
	})

	sort.Slice(database.Textures, func(first, second int) bool {
		return database.Textures[first].Name < database.Textures[second].Name
	})

	return database, nil
}

// readDesigner keeps the categories the coat of arms designer of Crusader
// Kings 3 lists the emblems under, and the problems with this folder's own
// lists.
func (d *Database) readDesigner(set *folders.Set) {
	designer := crusaderkings3.LoadDesigner(set)

	d.EmblemCategories = map[string]string{}

	for name, emblem := range designer.Emblems.All() {
		// The designer leaves out the emblems it hides; the editor offers every
		// emblem, so it lists a hidden one under its category all the same.
		if emblem.Category != "" {
			d.EmblemCategories[name] = emblem.Category
		}
	}

	d.readProblems(designer.Diagnostics)
}

// readsAs is the game whose way of reading coats of arms a folder is read in,
// judged the way Set.Game judges the whole set: the folders only Europa
// Universalis 5 or Crusader Kings 3 have, in it or in a folder loaded
// underneath it, are taken for that game, since a mod of either often has
// nothing of its own to tell it apart by. Victoria 3 otherwise, whose folders
// share their layout with every other game's.
func readsAs(configured []Folder) Game {
	for index := len(configured) - 1; index >= 0; index-- {
		if configured[index].Path == "" {
			continue
		}

		switch game := Detect(configured[index].Path); game {
		case GameCrusaderKings3, GameEuropaUniversalis5:
			return game
		}
	}

	return GameVictoria3
}

// readCoatsOfArms keeps what a folder holds of the coats of arms read by a
// game's package: the flags, the textures, the named colours and the
// problems. arms takes the part of a game's coat of arms every game has.
func readCoatsOfArms[A any, I coatofarms.Placement[I]](d *Database, data *coatofarms.Data[A], arms func(*A) *coatofarms.CoatOfArms[I]) {
	d.Palette = data.Colors

	readFlags(d, data, arms)
	d.readTextures(data.Textures)
	d.readProblems(data.Diagnostics)
}

// readFlags keeps the coats of arms this folder defines or changes. The rest
// belongs to the folders underneath it, which are listed as databases of
// their own.
func readFlags[A any, I coatofarms.Placement[I]](d *Database, data *coatofarms.Data[A], unwrap func(*A) *coatofarms.CoatOfArms[I]) {
	sources := sourceFiles{}

	for _, definition := range data.CoatOfArms.All() {
		arms := unwrap(definition)

		origin, ok := d.origin(&arms.Definition)
		if !ok {
			continue
		}

		flag := pdx.FromCoatOfArms(arms, origin)

		// The names, groups and hidden layers the editor keeps are comments in
		// the definition, which only its own text still has. A definition
		// put together from several files has no one text that holds all its
		// layers, so its layers stay as the game reads them.
		if len(arms.Origins) == 1 {
			if text, ok := sources.definition(origin); ok {
				layers, problems := pdx.ReadLayout(text, flag.Layers)
				flag.Layers = layers

				for _, problem := range problems {
					d.Problems = append(d.Problems, Problem{
						Path:    origin.Path,
						Message: fmt.Sprintf("%s: line %d: %s", arms.Key, origin.Line+problem.Line-1, problem.Message),
					})
				}
			}
		}

		d.Flags = append(d.Flags, flag)
	}
}

// sourceFiles holds the coat of arms files read for the text of their
// definitions, so that a file with many flags is read and parsed once.
type sourceFiles map[string]*sourceFile

type sourceFile struct {
	text     string
	document *script.Document
}

// definition returns the text of the definition at origin, from its key to
// its closing brace.
func (s sourceFiles) definition(origin pdx.Origin) (string, bool) {
	file, ok := s[origin.Path]
	if !ok {
		data, err := os.ReadFile(origin.Path)
		if err != nil {
			s[origin.Path] = nil

			return "", false
		}

		text := string(data)
		file = &sourceFile{text: text, document: script.Parse(text)}
		s[origin.Path] = file
	}

	if file == nil {
		return "", false
	}

	for _, field := range file.document.Fields {
		if field.Key == origin.Key && field.Line == origin.Line && field.End <= len(file.text) {
			return file.text[field.Start:field.End], true
		}
	}

	return "", false
}

// origin is where in this folder a coat of arms was written, which is the
// file the editor writes it back to. A flag the folder does not touch has
// none.
func (d *Database) origin(arms *definitions.Definition) (pdx.Origin, bool) {
	origin := pdx.Origin{Database: d.Name, Key: arms.Key}
	found := false

	// The last one wins: a folder that both defines a flag and injects into
	// it is edited where it said the most about it.
	for _, source := range arms.Origins {
		if !d.holds(source.Path) {
			continue
		}

		origin.File = filepath.Base(source.Path)
		origin.Path = source.Path
		origin.Line = source.Line
		found = true
	}

	return origin, found
}

func (d *Database) readTextures(textures []coatofarms.TextureFile) {
	for _, texture := range textures {
		if !d.holds(texture.Path) {
			continue
		}

		d.Textures = append(d.Textures, Texture{
			Name:     filepath.Base(texture.Path),
			Path:     texture.Path,
			Kind:     textureKinds[texture.Kind],
			Database: d.Name,
		})
	}
}

// readProblems keeps the diagnostics about this folder's own files that a mod
// author can act on. What the library reports at info severity is not a
// problem but a remark, such as one file overriding another, and would only
// bury the rest.
// readGameArt lists the interface artwork this folder holds.
func (d *Database) readGameArt(set *folders.Set) {
	d.GameArt = map[string]string{}

	for _, folder := range gameArtFolders {
		files, _ := set.Files(folder)

		for _, file := range files {
			if d.holds(file.Path) {
				d.GameArt[filepath.Base(file.Path)] = file.Path
			}
		}
	}
}

func (d *Database) readProblems(diagnostics ...report.Diagnostics) {
	for _, group := range diagnostics {
		for _, diagnostic := range group.Filter(report.SeverityWarning) {
			if !d.holds(diagnostic.Path) {
				continue
			}

			message := diagnostic.Message
			if diagnostic.Line > 0 {
				message = fmt.Sprintf("line %d: %s", diagnostic.Line, message)
			}

			if diagnostic.Subject != "" {
				message = diagnostic.Subject + ": " + message
			}

			d.Problems = append(d.Problems, Problem{Path: diagnostic.Path, Message: message})
		}
	}
}

// holds reports whether a file lies inside this folder, which is how what the
// folder itself holds is told apart from what it was loaded on top of. A
// folder holds the files of its downloadable content as well, which the
// library reads as folders of their own.
func (d *Database) holds(path string) bool {
	if path == "" {
		return false
	}

	relative, err := filepath.Rel(d.Path, path)

	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

func isDirectory(path string) bool {
	info, err := os.Stat(path)

	return err == nil && info.IsDir()
}

func isFile(path string) bool {
	info, err := os.Stat(path)

	return err == nil && info.Mode().IsRegular()
}
