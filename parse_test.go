package fountain

import (
	"os"
	"strings"
	"testing"
)

func TestParseTitlePage(t *testing.T) {
	input := "Title: My Movie\nAuthor: Jane Doe\n\nINT. ROOM - DAY\n"
	sp, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if sp.TitlePage["Title"] != "My Movie" {
		t.Errorf("Title = %q, want %q", sp.TitlePage["Title"], "My Movie")
	}
	if sp.TitlePage["Author"] != "Jane Doe" {
		t.Errorf("Author = %q, want %q", sp.TitlePage["Author"], "Jane Doe")
	}
}

func TestParseSceneHeading(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"INT. ROOM - DAY\n", "INT. ROOM - DAY"},
		{"EXT. PARK - NIGHT\n", "EXT. PARK - NIGHT"},
		{".FORCED HEADING\n", "FORCED HEADING"},
		{"I/E. DOORWAY\n", "I/E. DOORWAY"},
		{"EST. CITY - DAWN\n", "EST. CITY - DAWN"},
	}
	for _, tt := range tests {
		sp, err := Parse(strings.NewReader(tt.input))
		if err != nil {
			t.Fatal(err)
		}
		if len(sp.Elements) == 0 {
			t.Fatalf("no elements parsed from %q", tt.input)
		}
		el := sp.Elements[0]
		if el.Type != SceneHeading {
			t.Errorf("type = %v, want SceneHeading for %q", el.Type, tt.input)
		}
		if el.Text != tt.want {
			t.Errorf("text = %q, want %q", el.Text, tt.want)
		}
	}
}

func TestParseCharacterAndDialogue(t *testing.T) {
	input := "\nJOHN\nHello there.\n"
	sp, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	assertElement(t, sp, 0, Character, "JOHN")
	assertElement(t, sp, 1, Dialogue, "Hello there.")
}

func TestParseForcedCharacter(t *testing.T) {
	input := "\n@mccLOUD\nWhat's happening?\n"
	sp, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	assertElement(t, sp, 0, Character, "mccLOUD")
	assertElement(t, sp, 1, Dialogue, "What's happening?")
}

func TestParseParenthetical(t *testing.T) {
	input := "\nJOHN\n(whispering)\nI see them.\n"
	sp, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	assertElement(t, sp, 0, Character, "JOHN")
	assertElement(t, sp, 1, Parenthetical, "whispering")
	assertElement(t, sp, 2, Dialogue, "I see them.")
}

func TestParseDualDialogue(t *testing.T) {
	input := "\nBRICK\nScrew retirement.\n\nSTEEL ^\nScrew retirement.\n"
	sp, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	assertElement(t, sp, 0, Character, "BRICK")
	assertElement(t, sp, 1, Dialogue, "Screw retirement.")
	assertElement(t, sp, 2, DualDialogue, "STEEL")
	assertElement(t, sp, 3, Dialogue, "Screw retirement.")
}

func TestParseTransition(t *testing.T) {
	input := "\nSome action.\n\nCUT TO:\n\nINT. ROOM\n"
	sp, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, el := range sp.Elements {
		if el.Type == Transition && el.Text == "CUT TO:" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected Transition element with text CUT TO:")
	}
}

func TestParseForcedTransition(t *testing.T) {
	input := ">FADE IN:\n"
	sp, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	assertElement(t, sp, 0, Transition, "FADE IN:")
}

func TestParseCenteredText(t *testing.T) {
	input := "> THE END <\n"
	sp, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	assertElement(t, sp, 0, CenteredText, "THE END")
}

func TestParseLyric(t *testing.T) {
	input := "~Singing in the rain\n"
	sp, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	assertElement(t, sp, 0, Lyric, "Singing in the rain")
}

func TestParseSection(t *testing.T) {
	input := "# Act 1\n## Scene 1\n### Beat\n"
	sp, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	assertElement(t, sp, 0, Section, "Act 1")
	if sp.Elements[0].Depth != 1 {
		t.Errorf("depth = %d, want 1", sp.Elements[0].Depth)
	}
	assertElement(t, sp, 1, Section, "Scene 1")
	if sp.Elements[1].Depth != 2 {
		t.Errorf("depth = %d, want 2", sp.Elements[1].Depth)
	}
	assertElement(t, sp, 2, Section, "Beat")
	if sp.Elements[2].Depth != 3 {
		t.Errorf("depth = %d, want 3", sp.Elements[2].Depth)
	}
}

func TestParseSynopsis(t *testing.T) {
	input := "= A brief summary of this section.\n"
	sp, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	assertElement(t, sp, 0, Synopsis, "A brief summary of this section.")
}

func TestParsePageBreak(t *testing.T) {
	input := "===\n"
	sp, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	assertElement(t, sp, 0, PageBreak, "")
}

func TestParseNote(t *testing.T) {
	input := "[[Remember to add VFX here.]]\n"
	sp, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	assertElement(t, sp, 0, Note, "Remember to add VFX here.")
}

func TestParseForcedAction(t *testing.T) {
	input := "!FADE OUT.\n"
	sp, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	assertElement(t, sp, 0, Action, "FADE OUT.")
}

func TestParseBoneyard(t *testing.T) {
	input := "/* This is a comment. */\nSome action.\n"
	sp, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	// Boneyard is stripped entirely; only action remains.
	assertElement(t, sp, 0, Action, "Some action.")
}

func TestParseAction(t *testing.T) {
	input := "The door swings open. Light floods the room.\n"
	sp, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	assertElement(t, sp, 0, Action, "The door swings open. Light floods the room.")
}

func TestCharacters(t *testing.T) {
	input := "\nALICE\nHello.\n\nBOB\nHi.\n\nALICE\nHow are you?\n"
	sp, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	chars := sp.Characters()
	if len(chars) != 2 {
		t.Fatalf("got %d characters, want 2", len(chars))
	}
	if chars[0] != "ALICE" || chars[1] != "BOB" {
		t.Errorf("characters = %v, want [ALICE BOB]", chars)
	}
}

func TestParseBasicFixture(t *testing.T) {
	f, err := os.Open("testdata/basic.fountain")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	sp, err := Parse(f)
	if err != nil {
		t.Fatal(err)
	}

	if sp.TitlePage["Title"] != "Big Fish" {
		t.Errorf("Title = %q, want %q", sp.TitlePage["Title"], "Big Fish")
	}
	if sp.TitlePage["Author"] != "John August" {
		t.Errorf("Author = %q, want %q", sp.TitlePage["Author"], "John August")
	}

	chars := sp.Characters()
	expected := []string{"EDWARD", "FRIEND", "YOUNG EDWARD"}
	if len(chars) != len(expected) {
		t.Fatalf("characters = %v, want %v", chars, expected)
	}
	for i, name := range expected {
		if chars[i] != name {
			t.Errorf("characters[%d] = %q, want %q", i, chars[i], name)
		}
	}

	// Verify element type diversity.
	typeCounts := make(map[ElementType]int)
	for _, el := range sp.Elements {
		typeCounts[el.Type]++
	}

	assertTypePresent(t, typeCounts, Section, "Section")
	assertTypePresent(t, typeCounts, Synopsis, "Synopsis")
	assertTypePresent(t, typeCounts, SceneHeading, "SceneHeading")
	assertTypePresent(t, typeCounts, Action, "Action")
	assertTypePresent(t, typeCounts, Character, "Character")
	assertTypePresent(t, typeCounts, Parenthetical, "Parenthetical")
	assertTypePresent(t, typeCounts, Dialogue, "Dialogue")
	assertTypePresent(t, typeCounts, CenteredText, "CenteredText")
	assertTypePresent(t, typeCounts, PageBreak, "PageBreak")
	assertTypePresent(t, typeCounts, Lyric, "Lyric")
	assertTypePresent(t, typeCounts, Transition, "Transition")
	assertTypePresent(t, typeCounts, Note, "Note")
	assertTypePresent(t, typeCounts, DualDialogue, "DualDialogue")
}

func assertElement(t *testing.T, sp *Screenplay, idx int, wantType ElementType, wantText string) {
	t.Helper()
	if idx >= len(sp.Elements) {
		t.Fatalf("element[%d] does not exist (have %d elements)", idx, len(sp.Elements))
	}
	el := sp.Elements[idx]
	if el.Type != wantType {
		t.Errorf("element[%d].Type = %v, want %v", idx, el.Type, wantType)
	}
	if el.Text != wantText {
		t.Errorf("element[%d].Text = %q, want %q", idx, el.Text, wantText)
	}
}

func assertTypePresent(t *testing.T, counts map[ElementType]int, et ElementType, name string) {
	t.Helper()
	if counts[et] == 0 {
		t.Errorf("expected at least one %s element", name)
	}
}
