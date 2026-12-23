package rag

import (
	"fmt"
	"strings"

	"xiaoifei.top/go-rag/vector"
)

const contextPreamble = `Use the following excerpts from the document collection to answer the question.
Cite sources by filename when you draw from them. If the excerpts do not address the question, say so
before answering from general knowledge.`

const unknowSource = "(unknow source)"

func formatContext(hits []vector.Result) string {
	if len(hits) == 0 {
		return ""
	}
	var sb strings.Builder
	sb.WriteString(contextPreamble)
	sb.WriteString("\n\n--- Excerpts -—-\n\n")

	for i, h := range hits {
		source := h.Metadata["source"]
		if source == "" {
			source = unknowSource
		}

		fmt.Fprintf(&sb, "[%d] Source: %s (similarity %.2f)\n%s\n\n", i+1, source, h.Score, h.Content)
	}

	return strings.TrimSpace(sb.String())
}
