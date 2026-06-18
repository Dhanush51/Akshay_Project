package questionbank

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/akshay/obe-backend/internal/domain"
)

// Criteria captures the deterministic selection rules requested by the user.
type Criteria struct {
	Subject     string
	ClassLevel  string
	Count       int
	Difficulty  string // "" / "Mixed" means no difficulty filter
	Type        string // "" / "Mixed" means no type filter
	BloomLevels string // comma list; cycled across selected questions
	Thresholds  string // free text; used to derive a default marks value
}

var (
	marksTokenRe = regexp.MustCompile(`\d+(?:\.\d+)?`)
	marksHintRe  = regexp.MustCompile(`(?i)(\d+)\s*marks?`)
	digitsRe     = regexp.MustCompile(`\d+`)
)

// Select applies the rules to the parsed bank and returns ready-to-store
// questions. It is pure and deterministic: identical inputs yield identical,
// identically-ordered output.
func Select(rows []Row, c Criteria) []domain.Question {
	if c.Count <= 0 {
		c.Count = 10
	}
	defaultMarks := marksFromThresholds(c.Thresholds)
	blooms := splitCSV(c.BloomLevels)
	if len(blooms) == 0 {
		blooms = []string{"Understanding"}
	}
	wantDifficulty := normalizedFilter(c.Difficulty)
	wantType := normalizedFilter(c.Type)

	out := make([]domain.Question, 0, c.Count)
	for _, r := range rows {
		if wantDifficulty != "" && r.Difficulty != "" && normalize(r.Difficulty) != wantDifficulty {
			continue
		}
		if wantType != "" && r.Type != "" && !strings.Contains(normalize(r.Type), wantType) {
			continue
		}

		marks := r.Marks
		if marks <= 0 {
			marks = defaultMarks
		}
		answer := r.Answer
		if strings.TrimSpace(answer) == "" {
			answer = "Answer not provided in the uploaded question bank."
		}
		typ := r.Type
		if typ == "" {
			typ = defaultType(c.Type)
		}
		difficulty := r.Difficulty
		if difficulty == "" {
			difficulty = defaultDifficulty(c.Difficulty)
		}

		out = append(out, domain.Question{
			ContentRichText: r.Question,
			AnswerRichText:  answer,
			Type:            typ,
			BloomLevel:      blooms[len(out)%len(blooms)],
			Difficulty:      difficulty,
			OBEMapping:      fmt.Sprintf("CO%d", (len(out)%4)+1),
			Marks:           marks,
			ImageBase64:     r.ImageBase64,
		})
		if len(out) >= c.Count {
			break
		}
	}
	return out
}

// FromSyllabusText builds questions deterministically from free-text syllabus
// when no bank is uploaded. It extracts topic keywords and emits structured
// prompts — predictable and offline, never invented "facts".
func FromSyllabusText(text string, c Criteria) []domain.Question {
	if c.Count <= 0 {
		c.Count = 10
	}
	topics := extractTopics(text, c.Subject)
	marks := marksFromThresholds(c.Thresholds)
	blooms := splitCSV(c.BloomLevels)
	if len(blooms) == 0 {
		blooms = []string{"Understanding"}
	}
	class := c.ClassLevel
	if class == "" {
		class = "the selected class"
	}

	out := make([]domain.Question, 0, c.Count)
	for i := 0; i < c.Count; i++ {
		topic := topics[i%len(topics)]
		out = append(out, domain.Question{
			ContentRichText: fmt.Sprintf("Explain %s in the context of %s for %s.", topic, c.Subject, class),
			AnswerRichText:  fmt.Sprintf("A complete answer should define %s, connect it to %s, and include a clear example from the syllabus.", topic, c.Subject),
			Type:            defaultType(c.Type),
			BloomLevel:      blooms[i%len(blooms)],
			Difficulty:      defaultDifficulty(c.Difficulty),
			OBEMapping:      fmt.Sprintf("CO%d", (i%4)+1),
			Marks:           marks,
		})
	}
	return out
}

func normalizedFilter(v string) string {
	n := normalize(v)
	if n == "" || n == "mixed" || n == "any" || strings.Contains(n, "custom") {
		return ""
	}
	return n
}

func defaultType(v string) string {
	if t := strings.TrimSpace(v); t != "" && normalizedFilter(v) != "" {
		return t
	}
	return "Short Answer"
}

func defaultDifficulty(v string) string {
	if d := strings.TrimSpace(v); d != "" {
		return d
	}
	return "Medium"
}

func parseMarks(v string) int {
	m := marksTokenRe.FindString(v)
	if m == "" {
		return 0
	}
	f, err := strconv.ParseFloat(m, 64)
	if err != nil || f <= 0 {
		return 0
	}
	return int(f + 0.5)
}

func marksFromThresholds(thresholds string) int {
	if m := marksHintRe.FindStringSubmatch(thresholds); len(m) == 2 {
		if v, err := strconv.Atoi(m[1]); err == nil && v > 0 {
			return v
		}
	}
	return 1
}

func splitCSV(v string) []string {
	var out []string
	for _, p := range strings.Split(v, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func extractTopics(text, subject string) []string {
	cleaned := digitsRe.ReplaceAllString(text, " ")
	cleaned = regexp.MustCompile(`[^\p{L} ]+`).ReplaceAllString(cleaned, " ")
	ignored := map[string]bool{
		"class": true, "level": true, "subject": true, "section": true, "syllabus": true,
		"question": true, "questions": true, "answer": true, "marks": true, "from": true,
		"this": true, "with": true, "and": true, "the": true, "context": true,
	}
	seen := map[string]bool{}
	var topics []string
	for _, w := range strings.Fields(cleaned) {
		l := strings.ToLower(w)
		if len([]rune(l)) < 5 || ignored[l] || seen[l] {
			continue
		}
		seen[l] = true
		topics = append(topics, w)
		if len(topics) >= 8 {
			break
		}
	}
	if len(topics) == 0 {
		if subject != "" {
			return []string{subject}
		}
		return []string{"the given syllabus"}
	}
	return topics
}
