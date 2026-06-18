package service

import (
	"fmt"
	"sort"
	"strings"

	"github.com/akshay/obe-backend/internal/domain"
)

// labelSet holds the localised header words for a language.
type labelSet struct {
	paperTitle  string
	answerTitle string
	subject     string
	marks       string
	grade       string
	time        string
	bloom       string
}

var labels = map[string]labelSet{
	domain.LangEnglish: {"SUMMATIVE ASSESSMENT", "ANSWER KEY", "SUBJECT", "MARKS", "GRADE", "TIME", "Bloom's Taxonomy Coverage"},
	domain.LangKannada: {"ಸಂಕಲನಾತ್ಮಕ ಮೌಲ್ಯಮಾಪನ", "ಉತ್ತರ ಕೀಲಿ", "ವಿಷಯ", "ಅಂಕಗಳು", "ತರಗತಿ", "ಸಮಯ", "ಬ್ಲೂಮ್ಸ್ ಟ್ಯಾಕ್ಸಾನಮಿ ವ್ಯಾಪ್ತಿ"},
	domain.LangHindi:   {"योगात्मक मूल्यांकन", "उत्तर कुंजी", "विषय", "अंक", "कक्षा", "समय", "ब्लूम टैक्सोनॉमी कवरेज"},
}

func labelsFor(lang string) labelSet {
	if l, ok := labels[strings.ToLower(strings.TrimSpace(lang))]; ok {
		return l
	}
	return labels[domain.LangEnglish]
}

var romanNumerals = []string{"I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX", "X"}

// buildDocument converts a stored paper into the renderer view model.
func buildDocument(p *domain.QuestionPaper, answerKey bool) domain.PaperDocument {
	lab := labelsFor(p.Language)

	total := 0
	for _, q := range p.Questions {
		total += q.Marks
	}

	timeLabel := lab.time + ": ___"
	if p.Template.AllottedTime > 0 {
		timeLabel = fmt.Sprintf("%s: %d %s", lab.time, p.Template.AllottedTime/60, hoursWord(p.Language))
	}

	doc := domain.PaperDocument{
		InstitutionName: p.InstitutionName,
		Subject:         fmt.Sprintf("%s: %s", lab.subject, strings.ToUpper(p.CourseName)),
		Grade:           fmt.Sprintf("%s: %s", lab.grade, p.Program),
		TimeLabel:       timeLabel,
		MarksLabel:      fmt.Sprintf("%s: %d", lab.marks, total),
		TotalMarks:      total,
		Language:        languageTag(p.Language),
		IsAnswerKey:     answerKey,
	}
	if answerKey {
		doc.Title = lab.answerTitle
	} else {
		doc.Title = lab.paperTitle
	}

	doc.Sections, doc.BloomSummary = buildSections(p.Questions, answerKey, lab)
	return doc
}

func hoursWord(lang string) string {
	switch strings.ToLower(lang) {
	case domain.LangKannada:
		return "ಗಂಟೆ"
	case domain.LangHindi:
		return "घंटे"
	default:
		return "HRS"
	}
}

func languageTag(lang string) string {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case domain.LangKannada:
		return "kn"
	case domain.LangHindi:
		return "hi"
	default:
		return "en"
	}
}

type sectionAccum struct {
	name     string
	priority int
	items    []domain.Question
	marks    int
}

func buildSections(questions []domain.Question, answerKey bool, lab labelSet) ([]domain.PaperSection, string) {
	groups := map[string]*sectionAccum{}
	for _, q := range questions {
		key := strings.ToLower(strings.TrimSpace(q.Type))
		if key == "" {
			key = "questions"
		}
		acc, ok := groups[key]
		if !ok {
			acc = &sectionAccum{name: nonEmpty(q.Type, "Questions"), priority: typePriority(key, q.Marks)}
			groups[key] = acc
		}
		acc.items = append(acc.items, q)
		acc.marks += q.Marks
	}

	ordered := make([]*sectionAccum, 0, len(groups))
	for _, a := range groups {
		ordered = append(ordered, a)
	}
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].priority != ordered[j].priority {
			return ordered[i].priority < ordered[j].priority
		}
		return ordered[i].items[0].Marks < ordered[j].items[0].Marks
	})

	bloom := map[string]int{}
	var bloomOrder []string
	counter := 1
	sections := make([]domain.PaperSection, 0, len(ordered))
	for idx, acc := range ordered {
		sec := domain.PaperSection{
			Roman: romanNumerals[idx%len(romanNumerals)],
			Title: acc.name,
		}
		if len(acc.items) > 0 {
			per := acc.items[0].Marks
			sec.MarksLabel = fmt.Sprintf("%dx%d=%d", len(acc.items), per, acc.marks)
		}
		for _, q := range acc.items {
			lvl := q.BloomLevel
			if lvl == "" {
				lvl = "Unmapped"
			}
			if _, seen := bloom[lvl]; !seen {
				bloomOrder = append(bloomOrder, lvl)
			}
			bloom[lvl]++

			item := domain.PaperItem{
				Number:      counter,
				Text:        strings.ReplaceAll(q.ContentRichText, "\n", " "),
				ImageBase64: q.ImageBase64,
			}
			if answerKey {
				item.Answer = q.AnswerRichText
			}
			sec.Items = append(sec.Items, item)
			counter++
		}
		sections = append(sections, sec)
	}

	var sb strings.Builder
	sb.WriteString(lab.bloom + ": ")
	for _, lvl := range bloomOrder {
		fmt.Fprintf(&sb, "[%s: %d] ", lvl, bloom[lvl])
	}
	return sections, strings.TrimSpace(sb.String())
}

func typePriority(key string, marks int) int {
	switch {
	case strings.Contains(key, "mcq") || strings.Contains(key, "multiple"):
		return 1
	case strings.Contains(key, "fill") || strings.Contains(key, "blank"):
		return 2
	case marks <= 2:
		return 3
	default:
		return 4
	}
}

func nonEmpty(v, def string) string {
	if strings.TrimSpace(v) == "" {
		return def
	}
	return v
}
