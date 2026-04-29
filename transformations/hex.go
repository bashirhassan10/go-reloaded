package transformations

import (
	"fmt"
	"strconv"
	"strings"
)

// Hex looks for the marker "(Hex)" in a slice of words.
// When it finds it, it converts the previous word from
// hexadecimal (base 16) to decimal (base 10).
func Hex(s string) string {
	word := strings.Fields(s)

	// Loop through all words
	for i := 0; i < len(word); i++ {

		// Check if the current word is "(hex)"
		// and make sure there is a word before it
		if word[i] == "(hex)" && i > 0 {

			// Convert the previous word from hex to decimal
			con, err := strconv.ParseInt(word[i-1], 16, 64)

			// If conversion is successful (no error)
			if err == nil {

				// Replace the previous word with the decimal value
				word[i-1] = fmt.Sprint(con)
			}

			// Remove "(hex)" from the slice
			// word[:i] → everything before index i
			// word[i+1:] → everything after index i
			word = append(word[:i], word[i+1:]...)

			// Move index back by 1 so we don't skip elements
			i--
		}
	}

	// Return the updated slice
	return strings.Join(word, " ")
}
