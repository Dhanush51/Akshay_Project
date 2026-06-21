package domain

// PaperDocument is the renderer-agnostic view model for a printable paper.
// Building it in the service layer (not the renderer) keeps formatting logic
// testable and the renderer a thin adapter.
type PaperDocument struct {
	Title           string // e.g. "SUMMATIVE ASSESSMENT" (localised)
	InstitutionName string
	Subject         string
	Grade           string
	TimeLabel       string // e.g. "TIME: 1 HR"
	MarksLabel      string // e.g. "MARKS: 25"
	TotalMarks      int
	Language        string // english | kannada | hindi
	IsAnswerKey     bool
	Sections        []PaperSection
	BloomSummary    string
}

// PaperSection groups questions of one type with a marks header like "5x1=5".
type PaperSection struct {
	Roman      string // I, II, III ...
	Title      string
	MarksLabel string // "5x1=5" or empty
	Items      []PaperItem
}

// PaperItem is a single rendered question (or answer in answer-key mode).
type PaperItem struct {
	Number      int
	Text        string
	Answer      string // populated only for answer keys
	ImageBase64 string // optional PNG, base64 (no data: prefix)
}
