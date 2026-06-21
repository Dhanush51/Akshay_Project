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
	marksTokenRe  = regexp.MustCompile(`\d+(?:\.\d+)?`)
	marksHintRe   = regexp.MustCompile(`(?i)(\d+)\s*marks?`)
	sectionRuleRe = regexp.MustCompile(`(?i)^\s*(?:(section\s+[[:alnum:]]+)\s*:)?\s*(\d+)\s+([^()]+?)(?:\s*\(\s*(\d+)\s*marks?(?:\s+each)?\s*\))?\s*$`)
	digitsRe      = regexp.MustCompile(`\d+`)
)

type sectionRule struct {
	Name         string
	QuestionType string
	Count        int
	Marks        int
}

func (r sectionRule) title() string {
	if r.Name == "" {
		return r.QuestionType
	}
	return r.Name + ": " + r.QuestionType
}

// Select applies the rules to the parsed bank and returns ready-to-store
// questions. It is pure and deterministic: identical inputs yield identical,
// identically-ordered output.
func Select(rows []Row, c Criteria) []domain.Question {
	if c.Count <= 0 {
		c.Count = 10
	}
	if rules := sectionRulesFromThresholds(c.Thresholds, c.Count); len(rules) > 0 {
		return selectByRules(rows, c, rules)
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

		out = append(out, questionFromRow(r, typ, marks, answer, difficulty, blooms[len(out)%len(blooms)], len(out)))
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
	blooms := splitCSV(c.BloomLevels)
	if len(blooms) == 0 {
		blooms = []string{"Understanding"}
	}
	class := c.ClassLevel
	if class == "" {
		class = "the selected class"
	}

	if rules := sectionRulesFromThresholds(c.Thresholds, c.Count); len(rules) > 0 {
		return syllabusQuestionsFromRules(topics, c.Subject, class, c, rules, blooms)
	}

	marks := marksFromThresholds(c.Thresholds)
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

func selectByRules(rows []Row, c Criteria, rules []sectionRule) []domain.Question {
	blooms := splitCSV(c.BloomLevels)
	if len(blooms) == 0 {
		blooms = []string{"Understanding"}
	}
	wantDifficulty := normalizedFilter(c.Difficulty)
	used := make([]bool, len(rows))
	out := make([]domain.Question, 0, c.Count)

	for _, rule := range rules {
		needed := rule.Count
		for _, match := range []func(Row) bool{
			func(r Row) bool { return typeMatches(r.Type, rule.QuestionType) && marksMatch(r.Marks, rule.Marks) },
			func(r Row) bool { return typeMatches(r.Type, rule.QuestionType) },
			func(r Row) bool { return marksMatch(r.Marks, rule.Marks) },
			func(Row) bool { return true },
		} {
			for i, row := range rows {
				if needed == 0 {
					break
				}
				if used[i] || !match(row) || !difficultyMatches(row.Difficulty, wantDifficulty) {
					continue
				}
				used[i] = true
				answer := row.Answer
				if strings.TrimSpace(answer) == "" {
					answer = "Answer not provided in the uploaded question bank."
				}
				difficulty := row.Difficulty
				if difficulty == "" {
					difficulty = defaultDifficulty(c.Difficulty)
				}
				out = append(out, questionFromRow(row, rule.title(), rule.Marks, answer, difficulty, blooms[len(out)%len(blooms)], len(out)))
				needed--
			}
			if needed == 0 {
				break
			}
		}
	}
	return out
}

func questionFromRow(row Row, typ string, marks int, answer, difficulty, bloom string, index int) domain.Question {
	return domain.Question{
		ContentRichText: row.Question,
		AnswerRichText:  answer,
		Type:            typ,
		BloomLevel:      bloom,
		Difficulty:      difficulty,
		OBEMapping:      fmt.Sprintf("CO%d", (index%4)+1),
		Marks:           marks,
		ImageBase64:     row.ImageBase64,
	}
}

func syllabusQuestionsFromRules(topics []string, subject, class string, c Criteria, rules []sectionRule, blooms []string) []domain.Question {
	total := 0
	for _, rule := range rules {
		total += rule.Count
	}
	out := make([]domain.Question, 0, total)
	for _, rule := range rules {
		for i := 0; i < rule.Count; i++ {
			topic := topics[len(out)%len(topics)]
			out = append(out, domain.Question{
				ContentRichText: syllabusQuestionText(rule.QuestionType, topic, subject, class),
				AnswerRichText:  syllabusAnswerText(rule.QuestionType, topic, subject),
				Type:            rule.title(),
				BloomLevel:      blooms[len(out)%len(blooms)],
				Difficulty:      defaultDifficulty(c.Difficulty),
				OBEMapping:      fmt.Sprintf("CO%d", (len(out)%4)+1),
				Marks:           rule.Marks,
			})
		}
	}
	return out
}

func syllabusQuestionText(questionType, topic, subject, class string) string {
	switch {
	case isMCQ(questionType):
		return fmt.Sprintf("Choose the correct option: Which statement best describes %s in %s for %s?", topic, subject, class)
	case strings.Contains(normalize(questionType), "fill"):
		return fmt.Sprintf("Fill in the blank with the correct term related to %s in %s.", topic, subject)
	default:
		return fmt.Sprintf("Explain %s in the context of %s for %s.", topic, subject, class)
	}
}

func syllabusAnswerText(questionType, topic, subject string) string {
	switch {
	case isMCQ(questionType):
		return fmt.Sprintf("The correct option should accurately describe %s and its role in %s.", topic, subject)
	case strings.Contains(normalize(questionType), "fill"):
		return fmt.Sprintf("The blank should be filled with the key term that correctly matches %s.", topic)
	default:
		return fmt.Sprintf("A complete answer should define %s, connect it to %s, and include a clear example from the syllabus.", topic, subject)
	}
}

func sectionRulesFromThresholds(thresholds string, limit int) []sectionRule {
	var rules []sectionRule
	total := 0
	for _, line := range regexp.MustCompile(`[\r\n;]+`).Split(thresholds, -1) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		m := sectionRuleRe.FindStringSubmatch(line)
		if len(m) != 5 {
			continue
		}
		count, err := strconv.Atoi(m[2])
		if err != nil || count <= 0 {
			continue
		}
		if limit > 0 && total+count > limit {
			count = limit - total
		}
		if count <= 0 {
			break
		}
		marks := 1
		if m[4] != "" {
			if parsed, err := strconv.Atoi(m[4]); err == nil && parsed > 0 {
				marks = parsed
			}
		}
		rules = append(rules, sectionRule{
			Name:         strings.TrimSpace(m[1]),
			QuestionType: strings.TrimSpace(m[3]),
			Count:        count,
			Marks:        marks,
		})
		total += count
	}
	return rules
}

func difficultyMatches(actual, wanted string) bool {
	return wanted == "" || actual == "" || normalize(actual) == wanted
}

func marksMatch(actual, wanted int) bool {
	return actual > 0 && actual == wanted
}

func typeMatches(actual, wanted string) bool {
	a := normalize(actual)
	w := normalize(wanted)
	if a == "" || w == "" {
		return false
	}
	if isMCQ(a) && isMCQ(w) {
		return true
	}
	return strings.Contains(a, w) || strings.Contains(w, a)
}

func isMCQ(v string) bool {
	n := normalize(v)
	return strings.Contains(n, "mcq") || strings.Contains(n, "multiple choice") || strings.Contains(n, "objective")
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
