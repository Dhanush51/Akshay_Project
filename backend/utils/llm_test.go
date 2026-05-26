package utils

import "testing"

func TestFallbackDatasetQuestionsUsesQuestionBankRows(t *testing.T) {
	text := `Context
ROW_INDEX 1: Vanjarakatte English Medium School, Bola | | |
ROW_INDEX 2: Sl. No. | Topic | Main Question | category | Questions | Diagrams | Exam type | Exam Strength | Teacher |
ROW_INDEX 3: 1.0 | Linear Equations | Fill in the blanks | 1.0 | the degree of a linear equation is_________. | | SA1 | easy | Meghana |
ROW_INDEX 4: 1.0 | Linear Equations | Solve the following | 2.0 | two numbers are in the ratio 5:3 their sum is 64 find the numbers. | | SA1 | medium | Meghana |`

	questions := fallbackQuestions(text, "Mathematics", "Class 10", "Section A: 2 questions", "Understanding", "Medium", "Mixed", 2)

	if len(questions) != 2 {
		t.Fatalf("expected 2 questions, got %d: %#v", len(questions), questions)
	}
	if questions[0].ExcelRowIndex != 3 {
		t.Fatalf("expected row index 3, got %d", questions[0].ExcelRowIndex)
	}
	if questions[0].ContentRichText != "the degree of a linear equation is_________." {
		t.Fatalf("unexpected first question: %q", questions[0].ContentRichText)
	}
	if questions[0].Type != "Fill in the blanks" {
		t.Fatalf("expected row type, got %q", questions[0].Type)
	}
	if questions[1].Marks != 2 {
		t.Fatalf("expected marks from category column, got %d", questions[1].Marks)
	}
}
