// Package fountain parses and writes Fountain-format screenplays.
//
// Fountain spec reference: https://fountain.io/syntax
package fountain

// ElementType identifies the kind of a screenplay element.
type ElementType int

const (
	TitlePage     ElementType = iota
	SceneHeading              // INT./EXT. or forced with "."
	Action                    // narrative description
	Character                 // speaker cue (all-caps or @-forced)
	Parenthetical             // tone/direction hint in parens
	Dialogue                  // spoken text following a character cue
	DualDialogue              // character cue with ^ suffix
	Transition                // CUT TO:, DISSOLVE TO:, or forced with >
	CenteredText              // >text<
	Lyric                     // ~text
	Section                   // # heading
	Synopsis                  // = summary
	PageBreak                 // ===
	Note                      // [[text]]
	Boneyard                  // /* text */
	LineBreak                 // blank line preserved for round-trip
)

// Element is a single node in a parsed screenplay.
type Element struct {
	Type  ElementType
	Text  string // content with force markers stripped
	Depth int    // section depth (1–6) or 0 for non-sections
}

// Screenplay is the top-level result of parsing a Fountain file.
type Screenplay struct {
	TitlePage map[string]string // key→value from the title page block
	Elements  []Element         // ordered elements as they appear
}

// Characters returns deduplicated character names in order of first appearance.
func (s *Screenplay) Characters() []string {
	seen := make(map[string]bool)
	var names []string
	for _, el := range s.Elements {
		if el.Type != Character && el.Type != DualDialogue {
			continue
		}
		if !seen[el.Text] {
			seen[el.Text] = true
			names = append(names, el.Text)
		}
	}
	return names
}
