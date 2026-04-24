package fountain

import (
	"fmt"
	"io"
	"strings"
)

// Write serializes a Screenplay back to Fountain format.
func Write(sp *Screenplay, w io.Writer) error {
	wr := &writer{w: w}

	if len(sp.TitlePage) > 0 {
		wr.writeTitlePage(sp.TitlePage)
	}

	prevType := ElementType(-1)
	for _, el := range sp.Elements {
		needsBlank := elementNeedsBlankBefore(el.Type, prevType)
		if needsBlank {
			wr.line("")
		}
		wr.writeElement(el)
		prevType = el.Type
	}

	return wr.err
}

type writer struct {
	w   io.Writer
	err error
}

func (wr *writer) line(s string) {
	if wr.err != nil {
		return
	}
	_, wr.err = fmt.Fprintln(wr.w, s)
}

func (wr *writer) writeTitlePage(tp map[string]string) {
	// Write standard keys in conventional order, then any extras.
	order := []string{"Title", "Credit", "Author", "Source", "Draft date", "Contact"}
	written := make(map[string]bool)

	for _, key := range order {
		if val, ok := tp[key]; ok {
			wr.writeTitleEntry(key, val)
			written[key] = true
		}
	}
	for key, val := range tp {
		if !written[key] {
			wr.writeTitleEntry(key, val)
		}
	}
	wr.line("")
}

func (wr *writer) writeTitleEntry(key, val string) {
	lines := strings.Split(val, "\n")
	wr.line(key + ": " + lines[0])
	for _, continuation := range lines[1:] {
		wr.line("   " + continuation)
	}
}

func (wr *writer) writeElement(el Element) {
	switch el.Type {
	case SceneHeading:
		wr.line(el.Text)

	case Action:
		wr.line(el.Text)

	case Character:
		wr.line(strings.ToUpper(el.Text))

	case DualDialogue:
		wr.line(strings.ToUpper(el.Text) + " ^")

	case Parenthetical:
		wr.line("(" + el.Text + ")")

	case Dialogue:
		wr.line(el.Text)

	case Transition:
		wr.line(el.Text)

	case CenteredText:
		wr.line(">" + el.Text + "<")

	case Lyric:
		wr.line("~" + el.Text)

	case Section:
		prefix := strings.Repeat("#", el.Depth)
		wr.line(prefix + " " + el.Text)

	case Synopsis:
		wr.line("= " + el.Text)

	case PageBreak:
		wr.line("===")

	case Note:
		wr.line("[[" + el.Text + "]]")

	case Boneyard:
		wr.line("/* " + el.Text + " */")

	case LineBreak:
		wr.line("")
	}
}

func elementNeedsBlankBefore(current, prev ElementType) bool {
	if prev == ElementType(-1) {
		return false
	}
	switch current {
	case SceneHeading, Character, DualDialogue, Transition, Section, PageBreak:
		return true
	case Action:
		return prev != Action
	}
	return false
}
