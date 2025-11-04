package utils

import (
	"strings"
	"unicode"
)

func ChunkText(text string, chunkSize int, overlap int) []string {
	if chunkSize <= 0 {
		chunkSize = 1000
	}
	if overlap < 0 {
		overlap = 0
	}
	if overlap >= chunkSize {
		overlap = chunkSize / 2
	}

	text = strings.TrimSpace(text)
	if len(text) <= chunkSize {
		return []string{text}
	}

	var chunks []string
	start := 0

	for start < len(text) {
		end := start + chunkSize
		if end >= len(text) {
			chunks = append(chunks, text[start:])
			break
		}

		end = findBestSplitPoint(text, start, end)
		chunks = append(chunks, text[start:end])
		start = end - overlap
	}

	return chunks
}

func findBestSplitPoint(text string, start, maxEnd int) int {
	if maxEnd >= len(text) {
		return len(text)
	}

	for i := maxEnd; i > start; i-- {
		if text[i] == '\n' {
			return i
		}
	}

	for i := maxEnd; i > start; i-- {
		if text[i] == '.' || text[i] == '!' || text[i] == '?' {
			if i+1 < len(text) && unicode.IsSpace(rune(text[i+1])) {
				return i + 1
			}
		}
	}

	for i := maxEnd; i > start; i-- {
		if unicode.IsSpace(rune(text[i])) {
			return i
		}
	}

	return maxEnd
}

func CleanText(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	lines := strings.Split(text, "\n")
	var cleanLines []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			cleanLines = append(cleanLines, line)
		}
	}

	return strings.Join(cleanLines, "\n")
}

func TruncateText(text string, maxLength int) string {
	if len(text) <= maxLength {
		return text
	}

	if maxLength <= 3 {
		return text[:maxLength]
	}

	return text[:maxLength-3] + "..."
}

func ExtractKeywords(text string, maxKeywords int) []string {
	words := strings.FieldsFunc(text, func(c rune) bool {
		return !unicode.IsLetter(c) && !unicode.IsNumber(c)
	})

	wordCount := make(map[string]int)
	for _, word := range words {
		word = strings.ToLower(strings.TrimSpace(word))
		if len(word) > 2 && !isStopWord(word) {
			wordCount[word]++
		}
	}

	type wordFreq struct {
		word  string
		count int
	}

	var sortedWords []wordFreq
	for word, count := range wordCount {
		sortedWords = append(sortedWords, wordFreq{word, count})
	}

	for i := 0; i < len(sortedWords); i++ {
		for j := i + 1; j < len(sortedWords); j++ {
			if sortedWords[i].count < sortedWords[j].count {
				sortedWords[i], sortedWords[j] = sortedWords[j], sortedWords[i]
			}
		}
	}

	var keywords []string
	limit := maxKeywords
	if limit > len(sortedWords) {
		limit = len(sortedWords)
	}

	for i := 0; i < limit; i++ {
		keywords = append(keywords, sortedWords[i].word)
	}

	return keywords
}

func isStopWord(word string) bool {
	stopWords := map[string]bool{
		"the": true, "a": true, "an": true, "and": true, "or": true, "but": true,
		"in": true, "on": true, "at": true, "to": true, "for": true, "of": true,
		"with": true, "by": true, "is": true, "are": true, "was": true, "were": true,
		"be": true, "been": true, "have": true, "has": true, "had": true, "do": true,
		"does": true, "did": true, "will": true, "would": true, "could": true, "should": true,
		"can": true, "may": true, "might": true, "must": true, "shall": true,
		"this": true, "that": true, "these": true, "those": true, "i": true, "you": true,
		"he": true, "she": true, "it": true, "we": true, "they": true, "me": true,
		"him": true, "her": true, "us": true, "them": true, "my": true, "your": true,
		"his": true, "her": true, "its": true, "our": true, "their": true,
	}
	return stopWords[word]
}