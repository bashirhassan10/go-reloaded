package transformations

import (
	"regexp"
	"strings"
)

// Quote removes extra spaces inside quotes.
// Example:  ' hello '  → 'hello'
func Quote(s string) string {

	// Regex for single quotes
	// It finds: '   text   '
	reSingle := regexp.MustCompile(`'\s+(.*?)\s+'`)

	// Replace with: 'text'
	s = reSingle.ReplaceAllString(s, "'$1'")

	// Regex for double quotes
	// It finds: "   text   "
	reDouble := regexp.MustCompile(`"\s+(.*?)\s+"`)

	// Replace with: "text"
	s = reDouble.ReplaceAllString(s, `"$1"`)

	// Clean extra spaces in the full sentence
	return strings.Join(strings.Fields(s), " ")
}
