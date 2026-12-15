package pdx

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/kaiser-chris/pdx-parser-go/report"
	"github.com/kaiser-chris/pdx-parser-go/script"
)

// The game reads a coat of arms as a flat list of layers. What the editor
// adds to that, names, groups and hidden layers, it writes as comments, which
// the game skips (see Script):
//
//	textured_emblem = { # layer "Gold border"
//	# sub = { # layer "Canton"
//	# 	parent = "FRA"
//	# }
//	# group "Crest" {
//	colored_emblem = { # layer "Shield"
//	# } group "Crest"
//
// ReadLayout reads them back. People edit these files by hand, and a mistake
// in a comment changes nothing for the game, so nobody notices it there.
// ReadLayout therefore repairs what it can where it is, says what it did, and
// never gives up on the whole flag over one broken comment.

// LayoutProblem is a mistake ReadLayout found in the comments and how it read
// past it. Line counts from 1 at the first line of the definition.
type LayoutProblem struct {
	Line    int
	Message string
}

func (p LayoutProblem) String() string {
	return fmt.Sprintf("line %d: %s", p.Line, p.Message)
}

// layerOpening matches the start of a layer: a colored_emblem, a
// textured_emblem or a sub, assigned.
var layerOpening = regexp.MustCompile(`^(colored_emblem|textured_emblem|sub)\s*=`)

// placementOpening matches the start of a placement inside a layer.
var placementOpening = regexp.MustCompile(`^instance\s*=`)

// ReadLayout arranges the layers the parser read from a definition, flat and
// in the order they are written, by the comments in the definition's text:
// names, groups and hidden layers, which are commented out and so missing
// from flat.
//
// source is the definition as it is written, from its key to its closing
// brace. If the layers found in it do not match flat, as when other files
// inject layers into the definition, the comments cannot be matched up with
// the layers, and flat is returned as it is.
func ReadLayout(source string, flat []Layer) ([]Layer, []LayoutProblem) {
	if source == "" {
		return flat, nil
	}

	r := &layoutReader{
		lines: strings.Split(strings.ReplaceAll(source, "\r\n", "\n"), "\n"),
		flat:  flat,
		names: make([]string, len(flat)),

		placements: make([][]string, len(flat)),
	}

	r.read()

	if r.mismatch || r.next != len(flat) {
		return flat, nil
	}

	for index, names := range r.placements {
		namePlacements(flat[index], names)
	}

	for index, name := range r.names {
		flat[index].Info().Name = name
	}

	return r.root, r.problems
}

type layoutReader struct {
	lines []string
	flat  []Layer

	// next is the index in flat of the next layer the text writes out.
	next int

	// names are the names found for the layers of flat. They are given to
	// the layers only once the whole text has been matched up with them, so
	// that a text that does not match leaves the layers as they were.
	names []string

	// placements are the names found for the placements of the layers of
	// flat, given to them along with names.
	placements [][]string

	root   []Layer
	groups []openGroup

	problems []LayoutProblem

	mismatch bool
}

type openGroup struct {
	group *Group
	line  int
}

func (r *layoutReader) problem(line int, format string, args ...any) {
	r.problems = append(r.problems, LayoutProblem{Line: line + 1, Message: fmt.Sprintf(format, args...)})
}

// add puts a layer at the end of the innermost open group.
func (r *layoutReader) add(layer Layer) {
	if len(r.groups) == 0 {
		r.root = append(r.root, layer)

		return
	}

	group := r.groups[len(r.groups)-1].group
	group.Layers = append(group.Layers, layer)
}

// groupHidden reports whether any open group is hidden, which hides what is
// in it.
func (r *layoutReader) groupHidden() bool {
	for _, open := range r.groups {
		if open.group.Hidden {
			return true
		}
	}

	return false
}

func (r *layoutReader) read() {
	depth := 0

	for index := 0; index < len(r.lines); index++ {
		code, comment, delta := scanLine(r.lines[index])

		// Only what stands directly in the definition is a layer or a marker:
		// deeper down are the layers' own fields.
		if depth == 1 {
			switch trimmed := strings.TrimSpace(code); {
			case trimmed != "":
				if layerOpening.MatchString(trimmed) {
					r.realLayer(index, comment)
				}

			case comment != "":
				index = r.commentLine(index, comment)

				continue
			}
		}

		depth += delta
	}

	for len(r.groups) > 0 {
		open := r.groups[len(r.groups)-1]
		r.problem(open.line, "group %s is never closed: it is closed at the end of the flag", describeGroup(open.group))
		r.groups = r.groups[:len(r.groups)-1]
	}
}

// realLayer takes the next layer the game reads, with the name written after
// its opening brace.
func (r *layoutReader) realLayer(line int, comment string) {
	if r.next >= len(r.flat) {
		r.mismatch = true

		return
	}

	layer := r.flat[r.next]

	if mark, ok := r.mark(line, comment, markLayer); ok {
		r.accept(mark)
		r.names[r.next] = mark.name
	}

	r.placements[r.next] = r.placementNames(r.lines[line:], line)

	r.next++

	if r.groupHidden() {
		r.problem(line, "%s is drawn by the game although its group is hidden: it is shown hidden here, and saving comments it out",
			describeLayer(layer, r.names[r.next-1]))
	}

	r.add(layer)
}

// commentLine reads a line that is only a comment, directly in the
// definition: a hidden layer, a group's opening or closing, or a comment of
// the author's own, which is left alone. It returns the last line it read.
func (r *layoutReader) commentLine(line int, comment string) int {
	text := strings.TrimSpace(comment)

	if layerOpening.MatchString(strings.TrimSpace(uncommentAll(text))) {
		return r.hiddenLayer(line)
	}

	if closing, ok := strings.CutPrefix(text, "}"); ok {
		if mark, ok := r.mark(line, closing, markGroup); ok {
			r.accept(mark)
			r.closeGroup(line, mark)
		}

		return line
	}

	mark, ok := r.mark(line, text, markGroup)
	if !ok {
		return line
	}

	// A plain comment that happens to start with the word, such as "group of
	// stars", says nothing about a group: a marker names its group in quotes
	// or opens it with a brace.
	if !mark.quoted && !mark.brace && !mark.hidden {
		return line
	}

	r.accept(mark)

	if !mark.brace {
		// Without its brace the line could open a group or close one whose
		// closing lost its brace. A group of that name being open decides.
		if r.isOpen(mark.name) {
			r.problem(line, "the end of group %q has no }: read as closing it", mark.name)
			r.closeGroup(line, mark)

			return line
		}

		r.problem(line, "the start of group %s has no {: read as opening it", quoteOr(mark.name, "without a name"))
	}

	group := &Group{LayerInfo: LayerInfo{Name: mark.name, Hidden: mark.hidden}}
	r.add(group)
	r.groups = append(r.groups, openGroup{group: group, line: line})

	return line
}

func (r *layoutReader) isOpen(name string) bool {
	for _, open := range r.groups {
		if open.group.Name == name {
			return true
		}
	}

	return false
}

// closeGroup ends the group a closing marker names, and any opened inside it
// that were never closed. A closing that names no open group ends the
// innermost one.
func (r *layoutReader) closeGroup(line int, mark marker) {
	if len(r.groups) == 0 {
		r.problem(line, "the end of group %s has no start: ignored", quoteOr(mark.name, "without a name"))

		return
	}

	target := len(r.groups) - 1

	for index := len(r.groups) - 1; index >= 0; index-- {
		if r.groups[index].group.Name == mark.name {
			target = index

			break
		}
	}

	innermost := r.groups[len(r.groups)-1].group

	if r.groups[target].group.Name != mark.name {
		r.problem(line, "the end of group %s does not match the open group %s: it closes that one",
			quoteOr(mark.name, "without a name"), describeGroup(innermost))
	}

	for index := len(r.groups) - 1; index > target; index-- {
		r.problem(r.groups[index].line, "group %s is never closed: it is closed where group %s ends",
			describeGroup(r.groups[index].group), describeGroup(r.groups[target].group))
	}

	r.groups = r.groups[:target]
}

// hiddenLayer reads a commented out layer, which starts at line, and returns
// the last line of it. Its lines run until their braces balance. A block
// whose braces never balance ends where something else begins: a line that
// is not a comment, another layer or a group marker.
func (r *layoutReader) hiddenLayer(start int) int {
	var body []string

	balance := 0
	end := start

	for index := start; index < len(r.lines); index++ {
		code, comment, _ := scanLine(r.lines[index])
		if strings.TrimSpace(code) != "" || comment == "" {
			break
		}

		uncommented := uncommentOne(r.lines[index])
		if index == start {
			// The first line may be commented out more than once.
			uncommented = uncommentAll(comment)
		}

		if index > start && balance <= 1 && r.startsSomethingElse(comment, uncommented) {
			break
		}

		_, _, delta := scanLine(uncommented)
		balance += delta

		body = append(body, uncommented)
		end = index

		if balance <= 0 {
			break
		}
	}

	text := append([]string(nil), r.lines[start:end+1]...)

	_, firstComment, _ := scanLine(body[0])

	mark, _ := r.mark(start, firstComment, markLayer)
	r.accept(mark)
	name := mark.name

	switch {
	case balance > 0:
		r.problem(start, "hidden layer %s is missing %d closing brace(s): read as if they were there",
			quoteOr(name, "without a name"), balance)

		body = append(body, strings.Repeat("}", balance))

	case balance < 0:
		r.problem(end, "hidden layer %s has %d closing brace(s) too many: they are left out",
			quoteOr(name, "without a name"), -balance)

		body[len(body)-1] = dropClosingBraces(body[len(body)-1], -balance)
	}

	hidden := true
	if r.groupHidden() {
		// Its group hides it anyway; whether it is hidden of its own accord
		// is what its comment says.
		hidden = mark.hidden
	}

	layer, reason := decodeHiddenLayer(body)
	if layer == nil {
		r.problem(start, "hidden layer %s cannot be read (%s): it is kept as it is written", quoteOr(name, "without a name"), reason)

		r.add(&Unreadable{LayerInfo: LayerInfo{Name: name, Hidden: true}, Text: text, Reason: reason})

		return end
	}

	layer.Info().Name = name
	namePlacements(layer, r.placementNames(body, start))
	layer.Info().Hidden = hidden
	r.add(layer)

	return end
}

// startsSomethingElse reports whether a comment line in a hidden layer whose
// braces have not balanced is really where something else starts.
func (r *layoutReader) startsSomethingElse(comment, uncommented string) bool {
	code, _, _ := scanLine(uncommented)
	if layerOpening.MatchString(strings.TrimSpace(code)) {
		return true
	}

	text := strings.TrimSpace(comment)
	text = strings.TrimSpace(strings.TrimPrefix(text, "}"))

	word, rest := splitWord(text)

	return strings.EqualFold(word, markGroup) && strings.HasPrefix(strings.TrimSpace(rest), `"`)
}

// decodeHiddenLayer reads the uncommented lines of a hidden layer through the
// parser library, the same way the game would read them were they not
// commented out. It returns why not if they do not make one layer.
func decodeHiddenLayer(body []string) (Layer, string) {
	collector := &report.Collector{}
	text := "hidden_layer = {\n" + strings.Join(body, "\n") + "\n}"

	table, _ := readText(script.Parse(text), collector)

	if warnings := collector.Diagnostics.Filter(report.SeverityWarning); len(warnings) > 0 {
		return nil, warnings[0].Message
	}

	arms, ok := table.Get("hidden_layer")
	if !ok || len(arms.Layers) != 1 {
		return nil, "it is not one layer"
	}

	layer, ok := fromLayer(arms.Layers[0])
	if !ok {
		return nil, "it is not a layer the editor knows"
	}

	return layer, ""
}

// marker is what a layer's or a group's comment says.
type marker struct {
	name   string
	quoted bool
	hidden bool
	brace  bool

	// line is where the comment is, and problems what was wrong with it.
	// They are reported once the comment is taken for a marker, since a
	// comment of the author's own that only looks like one is none of the
	// editor's business.
	line     int
	problems []string
}

func (m *marker) problem(format string, args ...any) {
	m.problems = append(m.problems, fmt.Sprintf(format, args...))
}

// accept reports what was wrong with a comment taken for a marker.
func (r *layoutReader) accept(mark marker) {
	for _, problem := range mark.problems {
		r.problem(mark.line, "%s", problem)
	}
}

// mark reads a comment that should start with keyword, as in
// layer "Shield" or group "Crest" hidden {. It reports whether the comment is
// one at all; a comment of the author's own is not, and is left alone.
func (r *layoutReader) mark(line int, comment, keyword string) (marker, bool) {
	mark := marker{line: line}

	text := strings.TrimSpace(comment)

	word, rest := splitWord(text)
	if !strings.EqualFold(word, keyword) {
		// A slip of the finger in the keyword is read as the keyword when
		// the rest still looks like a marker.
		if !nearly(word, keyword) || !strings.HasPrefix(strings.TrimSpace(rest), `"`) {
			return marker{}, false
		}

		mark.problem("%q should be %q: read as %s", word, keyword, keyword)
	}

	rest = strings.TrimSpace(rest)

	if trimmed, ok := strings.CutSuffix(rest, "{"); ok {
		mark.brace = true
		rest = strings.TrimSpace(trimmed)
	}

	if before, last := lastWord(rest); last != "" && !strings.Contains(last, `"`) {
		switch {
		case strings.EqualFold(last, markHidden):
			mark.hidden = true
			rest = before

		case nearly(last, markHidden):
			mark.problem("%q should be %q: read as %s", last, markHidden, markHidden)

			mark.hidden = true
			rest = before
		}
	}

	mark.name, mark.quoted = readName(&mark, rest)

	return mark, true
}

// name reads the name of a marker, quoted as the editor writes it, or as a
// hand edit left it.
func readName(mark *marker, text string) (string, bool) {
	text = strings.TrimSpace(text)

	switch {
	case text == "":
		return "", false

	case strings.HasPrefix(text, `"`):
		inner := text[1:]

		if closing := closingQuote(inner); closing >= 0 {
			if after := strings.TrimSpace(inner[closing+1:]); after != "" {
				mark.problem("text after the name %q is ignored: %s", unescape(inner[:closing]), after)
			}

			return unescape(inner[:closing]), true
		}

		name := unescape(strings.TrimSpace(inner))
		mark.problem("the name %q has no closing quote: read to the end of the line", name)

		return name, true

	case strings.HasSuffix(text, `"`):
		name := strings.TrimSpace(strings.TrimSuffix(text, `"`))
		mark.problem("the name %q has no opening quote", name)

		return name, true
	}

	mark.problem("the name %q is not in quotes", text)

	return text, false
}

// closingQuote finds the quote that ends a quoted name, past any escaped
// quote in it, or -1.
func closingQuote(text string) int {
	for index := 0; index < len(text); index++ {
		switch text[index] {
		case '\\':
			index++
		case '"':
			return index
		}
	}

	return -1
}

func unescape(text string) string {
	return strings.NewReplacer(`\"`, `"`, `\\`, `\`).Replace(text)
}

// scanLine splits a line of script into its code and its comment, and counts
// how far its braces go in or out. Braces and hashes inside quotes are text.
func scanLine(line string) (code, comment string, delta int) {
	quoted := false

	for index := 0; index < len(line); index++ {
		switch line[index] {
		case '\\':
			if quoted {
				index++
			}
		case '"':
			quoted = !quoted
		case '#':
			if !quoted {
				return line[:index], line[index+1:], delta
			}
		case '{':
			if !quoted {
				delta++
			}
		case '}':
			if !quoted {
				delta--
			}
		}
	}

	return line, "", delta
}

// uncommentOne takes the comment mark off a line of a hidden layer: one hash,
// and the space the editor writes after it.
func uncommentOne(line string) string {
	text := strings.TrimLeft(line, " \t")
	text = strings.TrimPrefix(text, "#")

	return strings.TrimPrefix(text, " ")
}

// uncommentAll takes every comment mark off the front of a comment, which a
// line commented out twice has.
func uncommentAll(comment string) string {
	return strings.TrimLeft(comment, "# \t")
}

// dropClosingBraces removes count closing braces from the end of a line.
func dropClosingBraces(line string, count int) string {
	for ; count > 0; count-- {
		trimmed := strings.TrimRight(line, " \t")
		if !strings.HasSuffix(trimmed, "}") {
			break
		}

		line = trimmed[:len(trimmed)-1]
	}

	return line
}

// splitWord splits off the first word of a text, which ends at a space or a
// quote.
func splitWord(text string) (word, rest string) {
	end := strings.IndexAny(text, " \t\"{")
	if end < 0 {
		return text, ""
	}

	return text[:end], text[end:]
}

// lastWord splits off the last word of a text.
func lastWord(text string) (before, word string) {
	text = strings.TrimSpace(text)

	start := strings.LastIndexAny(text, " \t")
	if start < 0 {
		if strings.HasPrefix(text, `"`) {
			return text, ""
		}

		return "", text
	}

	return strings.TrimSpace(text[:start]), text[start+1:]
}

// nearly reports whether word is keyword with one letter wrong, missing,
// extra or swapped with its neighbour, which is what a slip of the finger
// does to a word.
func nearly(word, keyword string) bool {
	word = strings.ToLower(word)
	if word == keyword || len(word) < 4 {
		return false
	}

	return editDistance(word, keyword) <= 1 || swapped(word, keyword)
}

func swapped(word, keyword string) bool {
	if len(word) != len(keyword) {
		return false
	}

	for index := 0; index+1 < len(word); index++ {
		if word[index] != keyword[index] {
			return word[index] == keyword[index+1] && word[index+1] == keyword[index] &&
				word[index+2:] == keyword[index+2:]
		}
	}

	return false
}

func editDistance(first, second string) int {
	previous := make([]int, len(second)+1)
	current := make([]int, len(second)+1)

	for index := range previous {
		previous[index] = index
	}

	for i := 1; i <= len(first); i++ {
		current[0] = i

		for j := 1; j <= len(second); j++ {
			cost := 1
			if first[i-1] == second[j-1] {
				cost = 0
			}

			current[j] = min(previous[j]+1, current[j-1]+1, previous[j-1]+cost)
		}

		previous, current = current, previous
	}

	return previous[len(second)]
}

func quoteOr(name, otherwise string) string {
	if name == "" {
		return otherwise
	}

	return fmt.Sprintf("%q", name)
}

func describeGroup(group *Group) string {
	return quoteOr(group.Name, "without a name")
}

func describeLayer(layer Layer, name string) string {
	if name != "" {
		return fmt.Sprintf("%q", name)
	}

	return DisplayName(layer)
}

// placementNames reads the names written after the opening braces of a
// layer's placements, from the lines of the layer, the first of which opens
// it and is line first of the definition. A placement without a name has an
// empty one. A comment that does not name the placement in quotes is one of
// the author's own, and is left alone.
func (r *layoutReader) placementNames(lines []string, first int) []string {
	var names []string

	depth := 0

	for index, line := range lines {
		code, comment, delta := scanLine(line)

		if depth == 1 && placementOpening.MatchString(strings.TrimSpace(code)) {
			name := ""

			if mark, ok := r.mark(first+index, comment, markInstance); ok && mark.quoted {
				r.accept(mark)
				name = mark.name
			}

			names = append(names, name)
		}

		depth += delta

		if depth <= 0 {
			break
		}
	}

	return names
}

// namePlacements gives a layer's placements the names read for them, when
// there are as many names as placements: otherwise the text does not say
// which name belongs to which.
func namePlacements(layer Layer, names []string) {
	if len(names) != len(PlacementNames(layer)) {
		return
	}

	for index, name := range names {
		SetPlacementName(layer, index, name)
	}
}
