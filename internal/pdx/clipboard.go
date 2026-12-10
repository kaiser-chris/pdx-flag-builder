package pdx

import (
	"strings"

	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/report"
	"github.com/kaiser-chris/pdx-parser-go/script"
	"github.com/kaiser-chris/pdx-parser-go/victoria3"
)

// Clipping is what is copied from a flag: some layers, and the flag they came
// from, whose colours they may refer to.
type Clipping struct {
	Layers []Layer

	// Flag and File name the flag the layers were copied from. Both are empty
	// for layers read from script someone copied out of a file.
	Flag string
	File string

	// Colors are the colours of that flag, which the layers' references to
	// its slots mean. They are nil when they are not known.
	Colors Colors
}

// The first line of a clipping on the system clipboard, and the keys of the
// lines after it that say where the layers came from. Everything else in the
// header is the colours of that flag.
const (
	clipboardHeader = "# pdx-flag-builder layers"
	clipboardFlag   = "from"
	clipboardFile   = "file"
)

// clipboardKey is what the layers are wrapped in to be read.
const clipboardKey = "clipboard"

// ClipboardText writes a clipping for the system clipboard, from where
// another instance of the editor pastes it, or it is pasted into a file.
//
// It is the layers' script, as they stand in a coat of arms, under a header
// of comments that says which flag they came from and what that flag's
// colours are. The game skips comments, so the text is just as good pasted
// into a coat of arms by hand.
func ClipboardText(clipping Clipping) string {
	var text strings.Builder

	text.WriteString(clipboardHeader + "\n")
	text.WriteString("# " + clipboardFlag + " = " + quote(clipping.Flag) + "\n")
	text.WriteString("# " + clipboardFile + " = " + quote(clipping.File) + "\n")

	w := &writer{lineBreak: "\n"}
	w.colors(0, clipping.Colors)

	for line := range strings.Lines(w.text.String()) {
		text.WriteString("# " + line)
	}

	text.WriteString("\n")

	script := Script(Flag{Name: clipboardKey, Layers: clipping.Layers}, "\n")
	script = strings.TrimPrefix(script, clipboardKey+" = {\n")
	script = strings.TrimSuffix(script, "}")

	text.WriteString(strings.Trim(script, "\n") + "\n")

	return text.String()
}

// ReadClipboard reads layers from the system clipboard. Besides what
// ClipboardText writes, it takes layers' script copied out of a file, and a
// whole coat of arms, of which it takes the layers and the colours. Text with
// no layers in it is not a clipping.
func ReadClipboard(text string) (Clipping, bool) {
	text = strings.ReplaceAll(text, "\r\n", "\n")

	var clipping Clipping

	body := text

	if rest, ok := strings.CutPrefix(text, clipboardHeader+"\n"); ok {
		var colors strings.Builder

		body = ""

		for line := range strings.Lines(rest) {
			if body != "" || !strings.HasPrefix(line, "#") {
				body += line

				continue
			}

			code := strings.TrimSpace(strings.TrimPrefix(line, "#"))
			key, value, _ := strings.Cut(code, "=")

			switch strings.TrimSpace(key) {
			case clipboardFlag:
				clipping.Flag = unquoted(value)
			case clipboardFile:
				clipping.File = unquoted(value)
			default:
				colors.WriteString(code + "\n")
			}
		}

		flag, ok := readClipping(clipboardKey + " = {\n" + colors.String() + body + "\n}\n")
		if !ok {
			return Clipping{}, false
		}

		clipping.Layers = flag.Layers

		clipping.Colors = flag.Colors
		if clipping.Colors == nil {
			clipping.Colors = Colors{}
		}

		return clipping, true
	}

	// Layers' script on its own.
	if flag, ok := readClipping(clipboardKey + " = {\n" + body + "\n}\n"); ok {
		clipping.Layers = flag.Layers

		return clipping, true
	}

	// A whole coat of arms.
	if flag, ok := readClipping(body); ok {
		clipping.Layers = flag.Layers
		clipping.Flag = flag.Name

		clipping.Colors = flag.Colors
		if clipping.Colors == nil {
			clipping.Colors = Colors{}
		}

		return clipping, true
	}

	return Clipping{}, false
}

// readClipping reads text that holds one coat of arms with at least one layer,
// names, groups and hidden layers included.
func readClipping(text string) (Flag, bool) {
	document := script.Parse(text)
	if len(document.Fields) != 1 {
		return Flag{}, false
	}

	arms, _ := victoria3.ReadCoatOfArms(document, folders.File{}, &report.Collector{})
	if arms.Len() != 1 {
		return Flag{}, false
	}

	for key, definition := range arms.All() {
		flag := FromCoatOfArms(definition, Origin{Key: key})

		field := document.Fields[0]
		flag.Layers, _ = ReadLayout(text[field.Start:field.End], flag.Layers)

		if len(flag.Layers) == 0 {
			return Flag{}, false
		}

		return flag, true
	}

	return Flag{}, false
}

func unquoted(value string) string {
	value = strings.TrimSpace(value)

	if inner, ok := strings.CutPrefix(value, `"`); ok {
		if end := closingQuote(inner); end >= 0 {
			return unescape(inner[:end])
		}

		return unescape(inner)
	}

	return value
}
