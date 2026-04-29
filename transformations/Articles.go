package transformations

import (
	"strings"
)

// FixArticles corrects the use of "a" and "an" in a sentence.
// Rule:
// - Use "an" before words that start with vowel sounds (a, e, i, o, u)
// - Use "a" before words that start with consonant sounds
func FixArticles(s string) string {

	// Split the sentence into words
	f := strings.Fields(s)

	for i := 0; i < len(f); i++ {

		// Make sure there is a next word to check
		if i+1 < len(f) {

			// Get the first letter of the next word
			firstChar := string(f[i+1][0])

			// Check if the next word starts with a vowel
			isVowel := strings.ContainsAny(firstChar, "aeiouAEIOU")

			// If current word is "a" and next word starts with vowel → change to "an"
			if f[i] == "a" && isVowel {
				f[i] = "an"
			} else if f[i] == "A" && isVowel {
				f[i] = "An"
			}

			// If current word is "an" and next word starts with consonant → change to "a"
			if f[i] == "an" && !isVowel {
				f[i] = "a"
			} else if f[i] == "An" && !isVowel {
				f[i] = "A"
			}
		}
	}

	// Join the words back into a sentence
	return strings.Join(f, " ")
}