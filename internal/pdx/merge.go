package pdx

import (
	"github.com/kaiser-chris/pdx-parser-go/script"
)

// ErrNameTaken is returned by Merge when the coat of arms was renamed to a
// name the file already defines.
var ErrNameTaken = script.ErrKeyTaken

// byteOrderMark starts the files the game tools write. A file created from
// scratch gets one too, which is what the games expect of their script files.
const byteOrderMark = "\xef\xbb\xbf"

// Merge puts a coat of arms into the contents of a coat of arms file and
// returns the new contents.
//
// The definition read under key is replaced where it stands, so that
// everything around it, comments and variables included, stays as it was, and
// the flag keeps its place in the file. A file without such a definition gets
// the flag added at its end. key is the name the flag had when it was read,
// which lets a renamed flag replace its old definition; for a flag new to the
// file it is simply its name.
//
// The file's own line breaks and byte order mark are kept, and a file the
// parser had to read past something in is left alone: a definition left open
// by a missing brace runs to the end of the file, and replacing it would take
// everything after it along. The parser library's PutDefinition does the
// work; this only writes the flag for it.
func Merge(file string, flag Flag, key string) (merged string, replaced bool, err error) {
	return script.PutDefinition(file, key, flag.Name, Script(flag, "\n"))
}
