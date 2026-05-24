package hashid

import (
	"fmt"
	"strings"
)

func IdentifyHash(hash string) []HashMatch {
	var matches []HashMatch

	hash = strings.TrimSpace(hash)

	if hash == "" {
		return matches
	}

	hashLength := len(hash)

	for _, pattern := range patterns {
		confidence := 0.0

		if pattern.Regex.MatchString(hash) {
			confidence += 0.7
		}

		if pattern.Length > 0 && hashLength == pattern.Length {
			confidence += 0.15
		}

		if pattern.Prefix != "" && strings.HasPrefix(hash, pattern.Prefix) {
			confidence += 0.1
		}

		if confidence > 0.3 {
			description := fmt.Sprintf("%s (Length: %d)", pattern.Name, hashLength)

			matches = append(matches, HashMatch{
				HashType:    pattern.Name,
				Confidence:  confidence,
				Description: description,
			})
		}
	}

	for i := 0; i < len(matches); i++ {
		for j := i + 1; j < len(matches); j++ {
			if matches[j].Confidence > matches[i].Confidence {
				matches[i], matches[j] = matches[j], matches[i]
			}
		}
	}

	return matches
}