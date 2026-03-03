package linker

import (
	"strings"
	"unicode"
)

// levenshtein computes the Levenshtein edit distance between two strings.
func levenshtein(a, b string) int {
	ra := []rune(strings.ToLower(a))
	rb := []rune(strings.ToLower(b))
	la, lb := len(ra), len(rb)
	if la == 0 {
		return lb
	}
	if lb == 0 {
		return la
	}

	// Use two rows to save memory
	prev := make([]int, lb+1)
	curr := make([]int, lb+1)
	for j := 0; j <= lb; j++ {
		prev[j] = j
	}
	for i := 1; i <= la; i++ {
		curr[0] = i
		for j := 1; j <= lb; j++ {
			if ra[i-1] == rb[j-1] {
				curr[j] = prev[j-1]
			} else {
				m := prev[j-1]
				if prev[j] < m {
					m = prev[j]
				}
				if curr[j-1] < m {
					m = curr[j-1]
				}
				curr[j] = m + 1
			}
		}
		prev, curr = curr, prev
	}
	return prev[lb]
}

// nameSimilarity returns a 0.0-1.0 similarity score between two name strings
// using Levenshtein distance normalised by the longer string length.
func nameSimilarity(a, b string) float64 {
	if a == b {
		return 1.0
	}
	maxLen := len([]rune(a))
	if lb := len([]rune(b)); lb > maxLen {
		maxLen = lb
	}
	if maxLen == 0 {
		return 1.0
	}
	dist := levenshtein(a, b)
	return 1.0 - float64(dist)/float64(maxLen)
}

// keywords extracts lowercase word tokens from s, filtering stop words and
// punctuation. Used for topic overlap scoring.
func keywords(s string) map[string]struct{} {
	stopWords := map[string]bool{
		"a": true, "an": true, "the": true, "is": true, "are": true,
		"was": true, "were": true, "be": true, "been": true, "being": true,
		"have": true, "has": true, "had": true, "do": true, "does": true,
		"did": true, "will": true, "would": true, "could": true, "should": true,
		"may": true, "might": true, "shall": true, "can": true,
		"of": true, "in": true, "on": true, "at": true, "to": true, "for": true,
		"with": true, "by": true, "from": true, "and": true, "or": true, "but": true,
		"not": true, "no": true, "so": true, "if": true, "it": true, "this": true,
		"that": true, "we": true, "i": true, "you": true, "he": true, "she": true,
		"they": true, "our": true, "your": true, "their": true, "my": true,
	}
	words := strings.FieldsFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	out := make(map[string]struct{})
	for _, w := range words {
		w = strings.ToLower(w)
		if !stopWords[w] && len(w) > 2 {
			out[w] = struct{}{}
		}
	}
	return out
}

// topicOverlap returns a Jaccard similarity (0.0-1.0) between the keyword
// sets of two strings.
func topicOverlap(a, b string) float64 {
	ka := keywords(a)
	kb := keywords(b)
	if len(ka) == 0 && len(kb) == 0 {
		return 1.0
	}
	intersection := 0
	for w := range ka {
		if _, ok := kb[w]; ok {
			intersection++
		}
	}
	union := len(ka) + len(kb) - intersection
	if union == 0 {
		return 0
	}
	return float64(intersection) / float64(union)
}
