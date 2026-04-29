package transformations

import (
	"strings"
)

// Up looks for the marker "(up)" in a sentence.
// When it finds it, it converts the previous word
// to uppercase.
func Up(s string) string {

	// Split sentence into words
	word := strings.Fields(s)

	// Loop through all words
	for i := 0; i < len(word); i++ {

		// Check if current word is "(up)"
		// and make sure there is a word before it
		if word[i] == "(up)" && i > 0 {

			// Convert the previous word to uppercase
			word[i-1] = strings.ToUpper(word[i-1])

			// Remove "(up)" from the slice
			word = append(word[:i], word[i+1:]...)

			// Move index back to avoid skipping elements
			i--
		}
	}

	// Join words back into a sentence
	return strings.Join(word, " ")
}
