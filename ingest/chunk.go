package ingest

import (
	"strings"
	"unicode/utf8"
)

func chunk(text string, chunkSize int, overlap int) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}

	runes := []rune(text)
	n := len(runes)

	if n <= chunkSize {
		return []string{text}
	}

	if overlap < 0 {
		overlap = 0
	}

	if overlap >= chunkSize {
		overlap = chunkSize / 2
	}

	threshold := chunkSize * 7 / 10
	var chunks []string

	start := 0
	for start < n {
		end := start + chunkSize
		if end >= n {
			if part := strings.TrimSpace(string(runes[start:])); part != "" {
				chunks = append(chunks, part)
			}
			break
		}

		window := string(runes[start:end])
		switch {
		case strings.LastIndex(window, "\n\n") >= threshold:
			end = start + utf8.RuneCountInString(window[:strings.LastIndex(window, "\n\n")+2])
		case strings.LastIndex(window, ". ") >= threshold:
			end = start + utf8.RuneCountInString(window[:strings.LastIndex(window, ". ")+2])
		case strings.LastIndex(window, " ") >= threshold:
			end = start + utf8.RuneCountInString(window[:strings.LastIndex(window, " ")+1])
		}

		if part := strings.TrimSpace(string(runes[start:])); part != "" {
			chunks = append(chunks, part)
		}
		start = end - overlap
	}
	return chunks
}
