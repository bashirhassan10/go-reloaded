package transformations

import (
	"strings"
)

// Low looks for the marker "(Low)" in a sentence.
// When it finds it, it converts the previous word
// to lowercase.
func Low(s string) string {

	// Split sentence into words
	word := strings.Fields(s)

	// Loop through all words
	for i := 0; i < len(word); i++ {

		// Check if current word is "(low)"
		// and make sure there is a word before it
		if word[i] == "(low)" && i > 0 {

			// Convert the previous word to lowercase
			word[i-1] = strings.ToLower(word[i-1])

			// Remove "(low)" from the slice
			word = append(word[:i], word[i+1:]...)

			// Move index back so we don't skip elements
			i--
		}
	}

	// Join words back into a sentence
	return strings.Join(word, " ")
}
