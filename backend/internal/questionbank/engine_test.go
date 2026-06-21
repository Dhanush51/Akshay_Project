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

func TestFromSyllabusTextHonorsSectionRules(t *testing.T) {
	rules := "Section A: 10 MCQ (1 Mark each)\nSection B: 5 Short Answer (2 Marks each)"
	got := FromSyllabusText("Chapters: Geometry, Algebra, Trigonometry", Criteria{
		Subject:     "Math",
		ClassLevel:  "Class 10",
		Count:       15,
		Thresholds:  rules,
		BloomLevels: "Understanding, Applying",
	})
	if len(got) != 15 {
		t.Fatalf("expected 15, got %d", len(got))
	}
	for i := 0; i < 10; i++ {
		if got[i].Type != "Section A: MCQ" || got[i].Marks != 1 {
			t.Fatalf("question %d should be Section A MCQ worth 1 mark: %+v", i+1, got[i])
		}
	}
	for i := 10; i < 15; i++ {
		if got[i].Type != "Section B: Short Answer" || got[i].Marks != 2 {
			t.Fatalf("question %d should be Section B Short Answer worth 2 marks: %+v", i+1, got[i])
		}
	}
}

func TestSelectHonorsSectionRules(t *testing.T) {
	rows := []Row{
		{Question: "MCQ 1", Type: "MCQ", Marks: 1, Answer: "A"},
		{Question: "MCQ 2", Type: "Multiple Choice", Marks: 1, Answer: "B"},
		{Question: "Short 1", Type: "Short Answer", Marks: 2, Answer: "Step 1"},
		{Question: "Short 2", Type: "Short Answer", Marks: 2, Answer: "Step 2"},
	}
	got := Select(rows, Criteria{
		Subject:    "Math",
		Count:      4,
		Thresholds: "Section A: 2 MCQ (1 Mark each)\nSection B: 2 Short Answer (2 Marks each)",
	})
	if len(got) != 4 {
		t.Fatalf("expected 4, got %d", len(got))
	}
	if got[0].Type != "Section A: MCQ" || got[1].Type != "Section A: MCQ" {
		t.Fatalf("expected first section to be MCQ: %+v", got[:2])
	}
	if got[2].Type != "Section B: Short Answer" || got[3].Type != "Section B: Short Answer" {
		t.Fatalf("expected second section to be short answer: %+v", got[2:])
	}
	if got[0].Marks != 1 || got[1].Marks != 1 || got[2].Marks != 2 || got[3].Marks != 2 {
		t.Fatalf("marks did not follow rules: %+v", got)
	}
}
