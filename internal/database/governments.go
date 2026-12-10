package database

import (
	"sort"

	"github.com/kaiser-chris/pdx-parser-go/database"
	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/report"
	"github.com/kaiser-chris/pdx-parser-go/script"
)

// Government is one of Crusader Kings 3's kinds of government, as far as it
// decides how a realm's coat of arms is drawn: the shield it is cut to and
// framed with, which the game finds by the government's key, and where the
// coat of arms sits in that shield.
type Government struct {
	// Key is the government's name in its file, such as feudal_government.
	Key string

	// MaskOffset and MaskScale move and size the coat of arms inside the
	// shield, as fractions of it: a narrow shield shows a smaller part of the
	// coat of arms, from a little lower down, so that what is in its middle
	// sits in the middle of the shield.
	MaskOffset [2]float32
	MaskScale  [2]float32
}

// folderGovernments is where Crusader Kings 3 defines its governments.
var folderGovernments = folders.Folder{Path: "common/governments", Extension: ".txt"}

// The fields of a government that say how its realm's coat of arms is drawn.
const (
	keyRealmMaskOffset = "realm_mask_offset"
	keyRealmMaskScale  = "realm_mask_scale"
)

// readGovernments keeps the governments this folder defines. A folder of
// another game has none, and nothing is lost by looking.
func (d *Database) readGovernments(set *folders.Set) {
	files, _ := set.Files(folderGovernments)

	var own []folders.File

	for _, file := range files {
		if d.holds(file.Path) {
			own = append(own, file)
		}
	}

	for _, parsed := range database.ParseFiles(own, &report.Collector{}) {
		for _, field := range parsed.Document.Fields {
			if field.Value.IsBlock() {
				d.Governments = append(d.Governments, government(field))
			}
		}
	}
}

// government reads one definition, with the game's defaults for what it
// leaves out.
func government(field script.Field) Government {
	found := Government{Key: field.Key, MaskScale: [2]float32{1, 1}}

	if offset, ok := pair(field.Value, keyRealmMaskOffset); ok {
		found.MaskOffset = offset
	}

	if scale, ok := pair(field.Value, keyRealmMaskScale); ok {
		found.MaskScale = scale
	}

	return found
}

// pair reads a field of two numbers.
func pair(block script.Node, key string) ([2]float32, bool) {
	value, ok := block.Get(key)
	if !ok {
		return [2]float32{}, false
	}

	numbers, ok := value.Numbers()
	if !ok || len(numbers) != 2 {
		return [2]float32{}, false
	}

	return [2]float32{float32(numbers[0]), float32(numbers[1])}, true
}

// Governments are the governments of every folder, by key, a later folder's
// replacing an earlier one's of the same key, sorted by key.
func (s Set) Governments() []Government {
	byKey := map[string]Government{}

	for _, database := range s {
		for _, government := range database.Governments {
			byKey[government.Key] = government
		}
	}

	governments := make([]Government, 0, len(byKey))
	for _, government := range byKey {
		governments = append(governments, government)
	}

	sort.Slice(governments, func(first, second int) bool {
		return governments[first].Key < governments[second].Key
	})

	return governments
}
