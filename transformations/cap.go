package transformations

import (
	"strings"
)

// Cap looks for the marker "(Cap)" in a sentence.
// When it finds it, it capitalizes the previous word
// (first letter uppercase, rest lowercase).
func Cap(s string) string {

	// Split sentence into words
	word := strings.Fields(s)

	// Loop through all words
	for i := 0; i < len(word); i++ {

		// Check if current word is "(cap)"
		// and ensure there is a word before it
		if word[i] == "(cap)" && i > 0 {

			// Capitalize the previous word:
			// First letter → uppercase
			// Remaining letters → lowercase
			word[i-1] = strings.ToUpper(word[i-1][:1]) +
				strings.ToLower(word[i-1][1:])

			// Remove "(cap)" from the slice
			word = append(word[:i], word[i+1:]...)

			// Move index back to avoid skipping
			i--
		}
	}

	// Join words back into a sentence
	return strings.Join(word, " ")
}