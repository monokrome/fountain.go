package fountain

import (
	"bytes"
	"strings"
	"testing"
)

func TestWriteSceneHeading(t *testing.T) {
	sp := &Screenplay{
		Elements: []Element{
			{Type: SceneHeading, Text: "INT. ROOM - DAY"},
		},
	}
	got := writeToString(t, sp)
	if !strings.Contains(got, "INT. ROOM - DAY") {
		t.Errorf("output = %q, want scene heading", got)
	}
}

func TestWriteDialogueBlock(t *testing.T) {
	sp := &Screenplay{
		Elements: []Element{
			{Type: Character, Text: "JOHN"},
			{Type: Parenthetical, Text: "whispering"},
			{Type: Dialogue, Text: "I see them."},
		},
	}
	got := writeToString(t, sp)
	if !strings.Contains(got, "JOHN") {
		t.Error("missing character name")
	}
	if !strings.Contains(got, "(whispering)") {
		t.Error("missing parenthetical")
	}
	if !strings.Contains(got, "I see them.") {
		t.Error("missing dialogue")
	}
}

func TestWriteTitlePage(t *testing.T) {
	sp := &Screenplay{
		TitlePage: map[string]string{
			"Title":  "My Movie",
			"Author": "Jane Doe",
		},
	}
	got := writeToString(t, sp)
	if !strings.Contains(got, "Title: My Movie") {
		t.Error("missing title")
	}
	if !strings.Contains(got, "Author: Jane Doe") {
		t.Error("missing author")
	}
}

func TestWriteDualDialogue(t *testing.T) {
	sp := &Screenplay{
		Elements: []Element{
			{Type: Character, Text: "BRICK"},
			{Type: Dialogue, Text: "Screw retirement."},
			{Type: DualDialogue, Text: "STEEL"},
			{Type: Dialogue, Text: "Screw retirement."},
		},
	}
	got := writeToString(t, sp)
	if !strings.Contains(got, "STEEL ^") {
		t.Errorf("output = %q, want dual dialogue marker", got)
	}
}

func TestWriteAllTypes(t *testing.T) {
	sp := &Screenplay{
		Elements: []Element{
			{Type: Section, Text: "Act 1", Depth: 1},
			{Type: Synopsis, Text: "The beginning."},
			{Type: SceneHeading, Text: "INT. ROOM - DAY"},
			{Type: Action, Text: "A man enters."},
			{Type: Character, Text: "JOHN"},
			{Type: Dialogue, Text: "Hello."},
			{Type: Transition, Text: "CUT TO:"},
			{Type: CenteredText, Text: "THE END"},
			{Type: Lyric, Text: "la la la"},
			{Type: PageBreak},
			{Type: Note, Text: "Remember this."},
		},
	}
	got := writeToString(t, sp)
	checks := []string{
		"# Act 1",
		"= The beginning.",
		"INT. ROOM - DAY",
		"A man enters.",
		"JOHN",
		"Hello.",
		"CUT TO:",
		">THE END<",
		"~la la la",
		"===",
		"[[Remember this.]]",
	}
	for _, check := range checks {
		if !strings.Contains(got, check) {
			t.Errorf("output missing %q, got:\n%s", check, got)
		}
	}
}

func TestRoundTrip(t *testing.T) {
	input := `
ALICE
(excited)
Hello there!

BOB
Hi yourself.
`
	sp, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	if err := Write(sp, &buf); err != nil {
		t.Fatal(err)
	}

	sp2, err := Parse(strings.NewReader(buf.String()))
	if err != nil {
		t.Fatal(err)
	}

	if len(sp.Elements) != len(sp2.Elements) {
		t.Fatalf("element count: %d vs %d", len(sp.Elements), len(sp2.Elements))
	}
	for i := range sp.Elements {
		if sp.Elements[i].Type != sp2.Elements[i].Type {
			t.Errorf("element[%d].Type: %v vs %v", i, sp.Elements[i].Type, sp2.Elements[i].Type)
		}
		if sp.Elements[i].Text != sp2.Elements[i].Text {
			t.Errorf("element[%d].Text: %q vs %q", i, sp.Elements[i].Text, sp2.Elements[i].Text)
		}
	}
}

func writeToString(t *testing.T, sp *Screenplay) string {
	t.Helper()
	var buf bytes.Buffer
	if err := Write(sp, &buf); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}
