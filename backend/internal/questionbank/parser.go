// Package questionbank implements the deterministic question-paper engine.
// It parses an uploaded Excel question bank and selects questions using
// explicit, explainable rules — no AI/LLM involved. The same inputs always
// produce the same paper, which is exactly what schools need for audits.
package questionbank

import (
	"bytes"
	"encoding/base64"
	"strings"

	"github.com/xuri/excelize/v2"
)

// Row is one parsed question-bank entry.
type Row struct {
	Index       int // 1-based source row number
	Topic       string
	Type        string
	Marks       int
	Question    string
	Answer      string
	Difficulty  string
	ImageBase64 string // PNG/JPEG bytes (base64, no prefix), if the row had an image
}

// columnMap holds resolved 0-based column indexes for known headers.
type columnMap struct {
	question, answer, typ, marks, difficulty, topic int
	resolved                                        bool
}

func newColumnMap() columnMap {
	return columnMap{question: -1, answer: -1, typ: -1, marks: -1, difficulty: -1, topic: -1}
}

// header aliases (normalised, lower-case) → logical field.
var headerAliases = map[string]string{
	"questions": "question", "question": "question", "question text": "question",
	"answer": "answer", "answers": "answer", "answer key": "answer", "solution": "answer",
	"main question": "type", "type": "type", "question type": "type",
	"category": "marks", "marks": "marks", "mark": "marks",
	"exam strength": "difficulty", "difficulty": "difficulty", "level": "difficulty",
	"topic": "topic", "chapter": "topic", "unit": "topic",
}

// metadata values that should never be treated as a real question.
var metadataValues = map[string]bool{
	"questions": true, "question": true, "topic": true, "main question": true,
	"category": true, "diagrams": true, "exam type": true, "exam strength": true,
	"teacher": true, "sl no": true, "sl. no.": true, "sl.no": true, "school": true,
	"answer": true, "answers": true,
}

// Parse reads the first non-empty sheet of an xlsx file (provided as bytes) and
// returns the usable question rows together with any images embedded per row.
func Parse(data []byte) ([]Row, error) {
	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var rows []Row
	cols := newColumnMap()

	for _, sheet := range f.GetSheetList() {
		grid, err := f.GetRows(sheet)
		if err != nil || len(grid) == 0 {
			continue
		}
		for rIdx, cells := range grid {
			fields := trimAll(cells)
			if len(fields) == 0 {
				continue
			}
			// Try to lock the header layout from this row.
			if !cols.resolved {
				if detectHeader(fields, &cols) {
					continue
				}
			}

			text := pick(fields, cols.question, defaultQuestionIndex(fields))
			if !isUsableQuestion(text) {
				continue
			}

			row := Row{
				Index:      rIdx + 1,
				Question:   text,
				Topic:      pick(fields, cols.topic, -1),
				Answer:     pick(fields, cols.answer, -1),
				Type:       pick(fields, cols.typ, -1),
				Difficulty: pick(fields, cols.difficulty, -1),
				Marks:      parseMarks(pick(fields, cols.marks, -1)),
			}
			if img := imageForRow(f, sheet, rIdx+1, len(fields)); img != "" {
				row.ImageBase64 = img
			}
			rows = append(rows, row)
		}
		if len(rows) > 0 {
			break // first sheet that yields questions wins
		}
		cols = newColumnMap()
	}
	return rows, nil
}

func detectHeader(fields []string, cols *columnMap) bool {
	found := false
	tmp := newColumnMap()
	for i, f := range fields {
		if logical, ok := headerAliases[normalize(f)]; ok {
			switch logical {
			case "question":
				tmp.question = i
			case "answer":
				tmp.answer = i
			case "type":
				tmp.typ = i
			case "marks":
				tmp.marks = i
			case "difficulty":
				tmp.difficulty = i
			case "topic":
				tmp.topic = i
			}
			if logical == "question" {
				found = true
			}
		}
	}
	if found {
		tmp.resolved = true
		*cols = tmp
	}
	return found
}

func imageForRow(f *excelize.File, sheet string, row, cols int) string {
	for c := 1; c <= cols+2; c++ {
		cell, err := excelize.CoordinatesToCellName(c, row)
		if err != nil {
			continue
		}
		pics, err := f.GetPictures(sheet, cell)
		if err == nil && len(pics) > 0 {
			return base64.StdEncoding.EncodeToString(pics[0].File)
		}
	}
	return ""
}

// defaultQuestionIndex is the heuristic position used when no header is found
// (matches the common Vanjarakatte bank layout: question text in column 5).
func defaultQuestionIndex(fields []string) int {
	if len(fields) > 4 {
		return 4
	}
	return len(fields) - 1
}

func pick(fields []string, idx, fallback int) string {
	if idx >= 0 && idx < len(fields) {
		return fields[idx]
	}
	if fallback >= 0 && fallback < len(fields) {
		return fields[fallback]
	}
	return ""
}

func trimAll(in []string) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		out = append(out, strings.TrimSpace(s))
	}
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	return out
}

func normalize(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(strings.TrimSpace(s))), " ")
}

func isUsableQuestion(s string) bool {
	n := normalize(s)
	if n == "" || metadataValues[n] {
		return false
	}
	return len([]rune(n)) >= 8
}
