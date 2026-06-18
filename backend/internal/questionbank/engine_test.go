package questionbank

import (
	"bytes"
	"testing"

	"github.com/xuri/excelize/v2"
)

// buildBank creates an in-memory xlsx mimicking the school's question-bank
// layout: Sl.No | Topic | Main Question | Category | Questions | Diagrams | ...
func buildBank(t *testing.T) []byte {
	t.Helper()
	f := excelize.NewFile()
	rows := [][]any{
		{"Sl. No.", "Topic", "Main Question", "Category", "Questions", "Diagrams", "Exam type", "Exam Strength", "Teacher"},
		{1, "Linear Equations", "Fill in the blanks", 1, "the degree of a linear equation is _________.", "", "SA1", "easy", "Meghana"},
		{2, "Linear Equations", "Solve the following", 2, "two numbers are in the ratio 5:3 and their sum is 64; find the numbers.", "", "SA1", "medium", "Meghana"},
		{3, "Geometry", "Short Answer", 3, "state and prove the Pythagoras theorem with an example.", "", "SA2", "hard", "Ravi"},
	}
	for i, r := range rows {
		cell, _ := excelize.CoordinatesToCellName(1, i+1)
		if err := f.SetSheetRow("Sheet1", cell, &r); err != nil {
			t.Fatal(err)
		}
	}
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestParseExtractsUsableRows(t *testing.T) {
	rows, err := Parse(buildBank(t))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("expected 3 question rows, got %d: %+v", len(rows), rows)
	}
	if rows[0].Question != "the degree of a linear equation is _________." {
		t.Fatalf("unexpected question: %q", rows[0].Question)
	}
	if rows[0].Type != "Fill in the blanks" {
		t.Fatalf("unexpected type: %q", rows[0].Type)
	}
	if rows[1].Marks != 2 {
		t.Fatalf("expected marks 2 from category column, got %d", rows[1].Marks)
	}
	if rows[2].Difficulty != "hard" {
		t.Fatalf("expected difficulty 'hard', got %q", rows[2].Difficulty)
	}
}

func TestSelectIsDeterministicAndCapped(t *testing.T) {
	rows, _ := Parse(buildBank(t))
	c := Criteria{Subject: "Mathematics", ClassLevel: "Class 10", Count: 2, BloomLevels: "Understanding, Applying", Thresholds: "2 marks"}
	a := Select(rows, c)
	b := Select(rows, c)
	if len(a) != 2 {
		t.Fatalf("expected 2 selected (capped), got %d", len(a))
	}
	for i := range a {
		if a[i].ContentRichText != b[i].ContentRichText || a[i].Marks != b[i].Marks {
			t.Fatalf("selection is not deterministic at %d", i)
		}
	}
	if a[0].BloomLevel != "Understanding" || a[1].BloomLevel != "Applying" {
		t.Fatalf("bloom levels not cycled: %q %q", a[0].BloomLevel, a[1].BloomLevel)
	}
}

func TestSelectDifficultyFilter(t *testing.T) {
	rows, _ := Parse(buildBank(t))
	got := Select(rows, Criteria{Subject: "Math", Count: 10, Difficulty: "hard"})
	if len(got) != 1 || got[0].Difficulty != "hard" {
		t.Fatalf("difficulty filter failed: %+v", got)
	}
}

func TestFromSyllabusTextProducesCount(t *testing.T) {
	got := FromSyllabusText("Chapters: Geometry, Algebra, Trigonometry", Criteria{Subject: "Math", ClassLevel: "Class 10", Count: 5})
	if len(got) != 5 {
		t.Fatalf("expected 5, got %d", len(got))
	}
}
