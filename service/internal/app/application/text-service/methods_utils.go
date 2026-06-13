package text_service

import (
	"regexp"
	"strings"
)

func preprocessText(text string) string {
	text = strings.ReplaceAll(text, "\r", "\n")

	reHyphenBreak := regexp.MustCompile(`[­-‐-]\s*\n\s*`)
	text = reHyphenBreak.ReplaceAllString(text, "")

	text = strings.ReplaceAll(text, "\n", " ")
	text = strings.ReplaceAll(text, "\t", " ")

	text = strings.ReplaceAll(text, "\u200B", "")

	reSpace := regexp.MustCompile(`\s+`)
	text = reSpace.ReplaceAllString(text, " ")

	return strings.TrimSpace(text)
}

