package fountain

import (
	"bufio"
	"io"
	"regexp"
	"strings"
	"unicode"
)

var (
	boneyardRE = regexp.MustCompile(`(?s)/\*.*?\*/`)
	titleKeyRE = regexp.MustCompile(`^[A-Za-z][A-Za-z ]*:`)
)

var sceneHeadingPrefixes = []string{
	"INT.",
	"EXT.",
	"I/E.",
	"EST.",
	"INT/EXT",
	"INT./EXT.",
}

// Parse reads a Fountain screenplay from r and returns the parsed structure.
// Errors originate only from the underlying reader; malformed Fountain is
// tolerated and unrecognized lines become Action elements.
func Parse(r io.Reader) (*Screenplay, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}

	src := string(raw)
	titlePage := parseTitlePage(&src)

	// Strip boneyards.
	src = boneyardRE.ReplaceAllString(src, "")

	lines, err := scanLines(src)
	if err != nil {
		return nil, err
	}

	elements := parseElements(lines)

	return &Screenplay{
		TitlePage: titlePage,
		Elements:  elements,
	}, nil
}

func scanLines(src string) ([]string, error) {
	sc := bufio.NewScanner(strings.NewReader(src))
	sc.Buffer(make([]byte, 64*1024), 1024*1024)

	var lines []string
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	return lines, sc.Err()
}

func parseElements(lines []string) []Element {
	var elements []Element
	inDialogue := false

	nextNonBlank := func(from int) string {
		for j := from + 1; j < len(lines); j++ {
			if s := strings.TrimSpace(lines[j]); s != "" {
				return s
			}
		}
		return ""
	}

	prevNonBlank := func(from int) string {
		for j := from - 1; j >= 0; j-- {
			if s := strings.TrimSpace(lines[j]); s != "" {
				return s
			}
		}
		return ""
	}

	prevIsBlank := func(from int) bool {
		if from == 0 {
			return true
		}
		return strings.TrimSpace(lines[from-1]) == ""
	}

	for i, raw := range lines {
		trimmed := strings.TrimSpace(raw)

		// Blank line — ends dialogue and acts as a separator.
		if trimmed == "" {
			inDialogue = false
			continue
		}

		// Notes [[...]]
		if isNote(trimmed) {
			text := trimmed[2 : len(trimmed)-2]
			elements = append(elements, Element{Type: Note, Text: text})
			inDialogue = false
			continue
		}

		// Page breaks (=== or more)
		if isPageBreak(trimmed) {
			elements = append(elements, Element{Type: PageBreak})
			inDialogue = false
			continue
		}

		// Sections (# heading)
		if strings.HasPrefix(trimmed, "#") {
			depth, text := parseSection(trimmed)
			elements = append(elements, Element{Type: Section, Text: text, Depth: depth})
			inDialogue = false
			continue
		}

		// Synopses (= summary)
		if strings.HasPrefix(trimmed, "=") && !isPageBreak(trimmed) {
			text := strings.TrimSpace(trimmed[1:])
			elements = append(elements, Element{Type: Synopsis, Text: text})
			inDialogue = false
			continue
		}

		// Lyrics (~text)
		if strings.HasPrefix(trimmed, "~") {
			text := strings.TrimSpace(trimmed[1:])
			elements = append(elements, Element{Type: Lyric, Text: text})
			continue
		}

		// Centered text (>text<)
		if strings.HasPrefix(trimmed, ">") && strings.HasSuffix(trimmed, "<") {
			text := strings.TrimSpace(trimmed[1 : len(trimmed)-1])
			elements = append(elements, Element{Type: CenteredText, Text: text})
			inDialogue = false
			continue
		}

		// Scene headings
		if !inDialogue && prevIsBlank(i) && isSceneHeading(trimmed) {
			elements = append(elements, Element{Type: SceneHeading, Text: cleanSceneHeading(trimmed)})
			inDialogue = false
			continue
		}

		// Forced transitions (>text, but not centered >text<)
		if strings.HasPrefix(trimmed, ">") && !strings.HasSuffix(trimmed, "<") {
			text := strings.TrimSpace(trimmed[1:])
			elements = append(elements, Element{Type: Transition, Text: text})
			inDialogue = false
			continue
		}

		// Transitions (all-caps ending in TO:, with blank before and after)
		if !inDialogue && isTransition(trimmed) && prevIsBlank(i) {
			elements = append(elements, Element{Type: Transition, Text: trimmed})
			inDialogue = false
			continue
		}

		// Character cues (within dialogue context)
		if !inDialogue && prevIsBlank(i) && isCharacterCue(trimmed, nextNonBlank(i)) {
			isDual := strings.HasSuffix(trimmed, "^")
			name := extractCharacterName(trimmed)
			if isDual {
				elements = append(elements, Element{Type: DualDialogue, Text: name})
			} else {
				elements = append(elements, Element{Type: Character, Text: name})
			}
			inDialogue = true
			continue
		}

		// Inside dialogue: parenthetical or dialogue text
		if inDialogue {
			if strings.HasPrefix(trimmed, "(") && strings.HasSuffix(trimmed, ")") {
				text := strings.TrimSpace(trimmed[1 : len(trimmed)-1])
				elements = append(elements, Element{Type: Parenthetical, Text: text})
				continue
			}
			elements = append(elements, Element{Type: Dialogue, Text: trimmed})
			continue
		}

		// Forced action (!text)
		if strings.HasPrefix(trimmed, "!") {
			text := strings.TrimSpace(trimmed[1:])
			elements = append(elements, Element{Type: Action, Text: text})
			continue
		}

		// Default: action
		elements = append(elements, Element{Type: Action, Text: trimmed})

		_ = prevNonBlank // reserved for future use
	}

	return elements
}

func parseTitlePage(src *string) map[string]string {
	lines := strings.SplitN(*src, "\n", -1)
	firstIdx := -1
	for i, l := range lines {
		if strings.TrimSpace(l) != "" {
			firstIdx = i
			break
		}
	}
	if firstIdx < 0 || !titleKeyRE.MatchString(lines[firstIdx]) {
		return nil
	}

	tp := make(map[string]string)
	var currentKey string
	endIdx := len(lines)

	for i := firstIdx; i < len(lines); i++ {
		line := lines[i]
		if strings.TrimSpace(line) == "" {
			endIdx = i + 1
			break
		}
		if titleKeyRE.MatchString(line) {
			parts := strings.SplitN(line, ":", 2)
			currentKey = strings.TrimSpace(parts[0])
			tp[currentKey] = strings.TrimSpace(parts[1])
		} else if currentKey != "" {
			// Continuation of previous key (indented lines).
			existing := tp[currentKey]
			if existing != "" {
				existing += "\n"
			}
			tp[currentKey] = existing + strings.TrimSpace(line)
		}
	}

	if endIdx < len(lines) {
		*src = strings.Join(lines[endIdx:], "\n")
	} else {
		*src = ""
	}
	return tp
}

func isSceneHeading(line string) bool {
	if strings.HasPrefix(line, ".") && !strings.HasPrefix(line, "..") {
		return true
	}
	upper := strings.ToUpper(line)
	for _, p := range sceneHeadingPrefixes {
		if strings.HasPrefix(upper, p) {
			return true
		}
	}
	return false
}

func cleanSceneHeading(line string) string {
	if strings.HasPrefix(line, ".") && !strings.HasPrefix(line, "..") {
		return strings.TrimSpace(line[1:])
	}
	return line
}

func isCharacterCue(line, nextNonBlank string) bool {
	if nextNonBlank == "" {
		return false
	}
	cleaned := strings.TrimSuffix(line, "^")
	cleaned = strings.TrimSpace(cleaned)

	if strings.HasPrefix(cleaned, "@") {
		return true
	}
	if strings.HasSuffix(cleaned, "TO:") {
		return false
	}
	hasLetter := false
	for _, r := range cleaned {
		if unicode.IsLetter(r) {
			hasLetter = true
			if unicode.IsLower(r) {
				return false
			}
		}
	}
	return hasLetter
}

func extractCharacterName(line string) string {
	name := strings.TrimSuffix(line, "^")
	name = strings.TrimSpace(name)
	name = strings.TrimPrefix(name, "@")
	if paren := strings.Index(name, "("); paren > 0 {
		name = name[:paren]
	}
	return strings.TrimSpace(name)
}

func isTransition(line string) bool {
	if !strings.HasSuffix(line, "TO:") {
		return false
	}
	for _, r := range line {
		if unicode.IsLetter(r) && unicode.IsLower(r) {
			return false
		}
	}
	return true
}

func isNote(line string) bool {
	return strings.HasPrefix(line, "[[") && strings.HasSuffix(line, "]]")
}

func isPageBreak(line string) bool {
	if len(line) < 3 {
		return false
	}
	for _, r := range line {
		if r != '=' {
			return false
		}
	}
	return true
}

func parseSection(line string) (depth int, text string) {
	for _, r := range line {
		if r == '#' {
			depth++
		} else {
			break
		}
	}
	text = strings.TrimSpace(line[depth:])
	return
}
