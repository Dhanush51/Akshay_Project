package utils

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

var GeminiClient *genai.Client

func GeminiModelName() string {
	if model := strings.TrimSpace(os.Getenv("GEMINI_MODEL")); model != "" {
		return model
	}
	return "gemini-flash-latest"
}

func InitGemini() {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		fmt.Println("WARNING: GEMINI_API_KEY is not set.")
	}
	ctx := context.Background()
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		fmt.Println("Error initializing Gemini Client:", err)
		return
	}
	GeminiClient = client
}

// GenerateQuestionsResponse represents the expected JSON schema from the LLM
type GenerateQuestionsResponse struct {
	Questions []QuestionInput `json:"questions"`
}

type QuestionInput struct {
	ExcelRowIndex   int    `json:"excel_row_index"`
	ContentRichText string `json:"content_rich_text"`
	AnswerRichText  string `json:"answer_rich_text"`
	Type            string `json:"type"`
	BloomLevel      string `json:"bloom_level"`
	Difficulty      string `json:"difficulty"`
	OBEMapping      string `json:"obe_mapping"`
	Marks           int    `json:"marks"`
}

func GenerateQuestionsFromText(syllabusText, subject, classLevel, thresholds, bloomLevels, difficulty, qType string, count int, language string) ([]QuestionInput, error) {
	if GeminiClient == nil {
		InitGemini()
	}
	if GeminiClient == nil {
		if aiFallbackAllowed() {
			return fallbackQuestions(syllabusText, subject, classLevel, thresholds, bloomLevels, difficulty, qType, count), nil
		}
		return nil, errors.New("Gemini client is not initialized")
	}

	subject = strings.TrimSpace(subject)
	classLevel = strings.TrimSpace(classLevel)
	thresholds = strings.TrimSpace(thresholds)
	if subject == "" {
		return nil, errors.New("subject is required")
	}
	if count <= 0 {
		count = 10
	}
	if strings.TrimSpace(bloomLevels) == "" {
		bloomLevels = "Understanding"
	}
	if strings.TrimSpace(difficulty) == "" {
		difficulty = "Medium"
	}
	if strings.TrimSpace(qType) == "" {
		qType = "Mixed"
	}
	if strings.TrimSpace(language) == "" {
		language = "English"
	}

	var prompt string
	if strings.Contains(syllabusText, "Extract syllabus questions directly from this dataset:") {
		prompt = fmt.Sprintf(`You are an expert exam setter processing a raw Question Bank dataset.
Your STRICT task is to filter and SELECT questions verbatim from this dataset.
You MUST NOT invent, generate, or modify any questions.

Target Paper:
- Subject: %s
- Class Level: %s
- Section/Marks Constraints: %s

CRITICAL INSTRUCTIONS:
1. MAX COUNT: Return at most %d questions. If the dataset does not contain enough valid questions for the target subject, return fewer questions.
2. SUBJECT LOCK: Only pick rows that clearly match the target subject and class level. Do not fill the quota with questions from another subject.
3. TEMPLATE LOCK: Respect the requested section format, marks, and question type as closely as the dataset permits.
4. EXACT ROW MAPPING: Dataset rows start with "ROW_INDEX X:". Extract X exactly into "excel_row_index"; otherwise embedded images will be lost.

Filter Criteria:
- Final Count: UP TO %d questions maximum. Focus on Quality/Subject Match over quantity.
- Type: %s
- Bloom Level: %s
- Difficulty: %s
- Language: %s

Please return strictly a JSON object with a "questions" array.
Each question object must match this exact structure:
{
  "questions": [ { "excel_row_index": 2, "content_rich_text": "verbatim question from dataset", "answer_rich_text": "verbatim answer", "type": "type", "bloom_level": "level", "difficulty": "difficulty", "obe_mapping": "CO", "marks": 5 } ]
}

Dataset Content:
%s
`, subject, classLevel, thresholds, count, count, qType, bloomLevels, difficulty, language, syllabusText)
	} else {
		prompt = fmt.Sprintf(`You are an expert educator. Generate exactly %d highly relevant new questions based on this Syllabus.

Target Paper:
- Subject: %s
- Class Level: %s
- Section/Marks Constraints: %s

Requirements:
- Type: %s
- Bloom Levels: %s
- Difficulty: %s
- Target Language: %s
- Strict Subject Lock: Every question and answer must directly fit the target subject, class level, and syllabus. Do not add unrelated topics from any other subject.

Return strictly a JSON object with a "questions" array.
Each question object must match this exact structure:
{
  "questions": [ { "excel_row_index": 0, "content_rich_text": "question text", "answer_rich_text": "answer", "type": "type", "bloom_level": "level", "difficulty": "difficulty", "obe_mapping": "CO", "marks": 5 } ]
}

Syllabus Content:
%s
`, count, subject, classLevel, thresholds, qType, bloomLevels, difficulty, language, syllabusText)
	}

	ctx := context.Background()
	model := GeminiClient.GenerativeModel(GeminiModelName())
	model.SetTemperature(0.1)
	// Suggest Gemini to output JSON
	model.ResponseMIMEType = "application/json"

	resp, err := model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		if aiFallbackAllowed() {
			fmt.Println("WARNING: Gemini unavailable; using local development fallback:", sanitizeProviderError(err))
			return fallbackQuestions(syllabusText, subject, classLevel, thresholds, bloomLevels, difficulty, qType, count), nil
		}
		return nil, errors.New(sanitizeProviderError(err))
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return nil, errors.New("empty response from Gemini")
	}

	content := ""
	for _, part := range resp.Candidates[0].Content.Parts {
		if textPart, ok := part.(genai.Text); ok {
			content += string(textPart)
		}
	}

	// Clean Markdown if Gemini still adds it despite instruction
	content = strings.TrimSpace(content)

	// Robust JSON extraction
	start := strings.Index(content, "{")
	end := strings.LastIndex(content, "}")
	if start != -1 && end != -1 && end > start {
		content = content[start : end+1]
	}

	var result GenerateQuestionsResponse
	err = json.Unmarshal([]byte(content), &result)
	if err != nil {
		fmt.Println("CRITICAL JSON PARSE ERROR. Raw Content:", content)
		return nil, errors.New("failed to parse AI response into JSON: " + err.Error())
	}

	var filtered []QuestionInput
	for _, q := range result.Questions {
		q.ContentRichText = strings.TrimSpace(q.ContentRichText)
		q.AnswerRichText = strings.TrimSpace(q.AnswerRichText)
		if q.ContentRichText == "" {
			continue
		}
		if q.Type == "" {
			q.Type = qType
		}
		if q.BloomLevel == "" {
			q.BloomLevel = bloomLevels
		}
		if q.Difficulty == "" {
			q.Difficulty = difficulty
		}
		if q.Marks <= 0 {
			q.Marks = 1
		}
		filtered = append(filtered, q)
	}

	return filtered, nil
}

func aiFallbackAllowed() bool {
	configured := strings.ToLower(strings.TrimSpace(os.Getenv("AI_ALLOW_FALLBACK")))
	if configured == "true" || configured == "1" || configured == "yes" {
		return true
	}
	if configured == "false" || configured == "0" || configured == "no" {
		return false
	}
	return gin.Mode() != gin.ReleaseMode
}

func fallbackQuestions(syllabusText, subject, classLevel, thresholds, bloomLevels, difficulty, qType string, count int) []QuestionInput {
	if count <= 0 {
		count = 1
	}
	if datasetQuestions := fallbackDatasetQuestions(syllabusText, thresholds, bloomLevels, difficulty, qType, count); len(datasetQuestions) > 0 {
		return datasetQuestions
	}
	topics := extractTopics(syllabusText, subject)
	marks := extractMarks(thresholds)
	bloom := firstCSV(bloomLevels, "Understanding")
	if qType == "" {
		qType = "Short Answer"
	}
	if difficulty == "" {
		difficulty = "Medium"
	}
	if classLevel == "" {
		classLevel = "the selected class"
	}

	questions := make([]QuestionInput, 0, count)
	for i := 0; i < count; i++ {
		topic := topics[i%len(topics)]
		questions = append(questions, QuestionInput{
			ContentRichText: fmt.Sprintf("Explain %s in the context of %s for %s.", topic, subject, classLevel),
			AnswerRichText:  fmt.Sprintf("A complete answer should define %s, connect it to %s, and include a clear example or working step from the syllabus.", topic, subject),
			Type:            qType,
			BloomLevel:      bloom,
			Difficulty:      difficulty,
			OBEMapping:      fmt.Sprintf("CO%d", (i%4)+1),
			Marks:           marks,
		})
	}
	return questions
}

func fallbackDatasetQuestions(text, thresholds, bloomLevels, difficulty, qType string, count int) []QuestionInput {
	rowRe := regexp.MustCompile(`^ROW_INDEX\s+(\d+):\s*(.*)$`)
	questionIndex := 4
	typeIndex := 2
	marksIndex := 3
	difficultyIndex := 7
	bloom := firstCSV(bloomLevels, "Understanding")
	defaultMarks := extractMarks(thresholds)
	if qType == "" {
		qType = "Question"
	}
	if difficulty == "" {
		difficulty = "Medium"
	}

	var selected []QuestionInput
	for _, line := range strings.Split(text, "\n") {
		match := rowRe.FindStringSubmatch(strings.TrimSpace(line))
		if len(match) != 3 {
			continue
		}
		rowIndex, _ := strconv.Atoi(match[1])
		fields := splitDatasetFields(match[2])
		if len(fields) == 0 {
			continue
		}
		if headerQuestionIndex, ok := detectHeaderIndexes(fields); ok {
			questionIndex = headerQuestionIndex
			typeIndex = findHeaderIndex(fields, []string{"main question", "type", "question type"}, typeIndex)
			marksIndex = findHeaderIndex(fields, []string{"category", "marks", "mark"}, marksIndex)
			difficultyIndex = findHeaderIndex(fields, []string{"exam strength", "difficulty"}, difficultyIndex)
			continue
		}
		if questionIndex >= len(fields) {
			continue
		}

		questionText := strings.TrimSpace(fields[questionIndex])
		if !isUsableDatasetQuestion(questionText) {
			continue
		}

		rowType := qType
		if typeIndex >= 0 && typeIndex < len(fields) && strings.TrimSpace(fields[typeIndex]) != "" {
			rowType = strings.TrimSpace(fields[typeIndex])
		}

		rowDifficulty := difficulty
		if difficultyIndex >= 0 && difficultyIndex < len(fields) && strings.TrimSpace(fields[difficultyIndex]) != "" {
			rowDifficulty = strings.TrimSpace(fields[difficultyIndex])
		}

		marks := defaultMarks
		if marksIndex >= 0 && marksIndex < len(fields) {
			marks = parseMarks(fields[marksIndex], defaultMarks)
		}

		selected = append(selected, QuestionInput{
			ExcelRowIndex:   rowIndex,
			ContentRichText: questionText,
			AnswerRichText:  "Answer not provided in the uploaded question bank.",
			Type:            rowType,
			BloomLevel:      bloom,
			Difficulty:      rowDifficulty,
			OBEMapping:      fmt.Sprintf("CO%d", (len(selected)%4)+1),
			Marks:           marks,
		})
		if len(selected) >= count {
			break
		}
	}
	return selected
}

func splitDatasetFields(row string) []string {
	parts := strings.Split(row, "|")
	fields := make([]string, 0, len(parts))
	for _, part := range parts {
		fields = append(fields, strings.TrimSpace(part))
	}
	for len(fields) > 0 && fields[len(fields)-1] == "" {
		fields = fields[:len(fields)-1]
	}
	return fields
}

func detectHeaderIndexes(fields []string) (int, bool) {
	for i, field := range fields {
		normalized := normalizeHeader(field)
		if normalized == "questions" || normalized == "question" {
			return i, true
		}
	}
	return -1, false
}

func findHeaderIndex(fields []string, names []string, fallback int) int {
	for i, field := range fields {
		normalized := normalizeHeader(field)
		for _, name := range names {
			if normalized == name {
				return i
			}
		}
	}
	return fallback
}

func normalizeHeader(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.Join(strings.Fields(value), " ")
	return value
}

func isUsableDatasetQuestion(value string) bool {
	normalized := normalizeHeader(value)
	if normalized == "" {
		return false
	}
	metadata := map[string]bool{
		"questions":      true,
		"question":       true,
		"topic":          true,
		"main question":  true,
		"category":       true,
		"diagrams":       true,
		"exam type":      true,
		"exam strength":  true,
		"teacher":        true,
		"sl no":          true,
		"sl. no.":        true,
		"school":         true,
		"vanjarakatte":   true,
		"english medium": true,
	}
	if metadata[normalized] {
		return false
	}
	return len([]rune(normalized)) >= 8
}

func parseMarks(value string, fallback int) int {
	re := regexp.MustCompile(`\d+(?:\.\d+)?`)
	match := re.FindString(value)
	if match == "" {
		return fallback
	}
	parsed, err := strconv.ParseFloat(match, 64)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return int(parsed + 0.5)
}

func extractTopics(text, subject string) []string {
	re := regexp.MustCompile(`[^a-zA-Z0-9 ]+`)
	cleaned := re.ReplaceAllString(text, " ")
	ignored := map[string]bool{
		"class": true, "level": true, "subject": true, "strict": true, "thresholds": true,
		"section": true, "format": true, "syllabus": true, "context": true, "question": true,
		"questions": true, "answer": true, "marks": true, "extract": true, "dataset": true,
		"directly": true, "from": true, "this": true, "with": true, "and": true, "the": true,
	}
	var topics []string
	seen := map[string]bool{}
	for _, word := range strings.Fields(cleaned) {
		lower := strings.ToLower(word)
		if len(lower) < 5 || ignored[lower] || seen[lower] {
			continue
		}
		seen[lower] = true
		topics = append(topics, word)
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

func extractMarks(thresholds string) int {
	re := regexp.MustCompile(`(?i)(\d+)\s*marks?`)
	match := re.FindStringSubmatch(thresholds)
	if len(match) < 2 {
		return 1
	}
	var marks int
	if _, err := fmt.Sscanf(match[1], "%d", &marks); err != nil || marks <= 0 {
		return 1
	}
	return marks
}

func firstCSV(value, fallback string) string {
	for _, part := range strings.Split(value, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			return part
		}
	}
	return fallback
}

func sanitizeProviderError(err error) string {
	if err == nil {
		return ""
	}
	re := regexp.MustCompile(`(?i)(key=)[^&\s"]+`)
	return re.ReplaceAllString(err.Error(), "${1}REDACTED")
}
