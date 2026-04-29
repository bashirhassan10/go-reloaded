package transformations

import (
	"fmt"
	"strconv"
	"strings"
)

// bin looks for the marker "(bin)" in a slice of words.
// When it finds it, it converts the previous word from
// binary (base 2) to decimal (base 10).
func Bin(s string) string {
	word := strings.Fields(s)

	// Loop through all words
	for i := 0; i < len(word); i++ {

		// Check if current word is "(bin)"
		// and make sure there is a word before it
		if word[i] == "(bin)" && i > 0 {

			// Convert previous word from binary to decimal
			con, err := strconv.ParseInt(word[i-1], 2, 64)

			// If conversion is successful
			if err == nil {

				// Replace previous word with decimal value
				word[i-1] = fmt.Sprint(con)
			}

			// Remove "(bin)" from the slice
			word = append(word[:i], word[i+1:]...)

			// Move index back so we don't skip elements
			i--
		}
	}

	// Return updated slice
	return strings.Join(word, " ")
}