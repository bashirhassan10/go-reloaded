package transformations

import (
	"regexp"
	"strings"
)

// Punct fixes spacing around punctuation.
// - Removes spaces before punctuation
// - Ensures one space after punctuation
func Punct(s string) string {

	// 1. Remove spaces BEFORE punctuation
	// Example: "hello , world !" → "hello, world!"
	reBefore := regexp.MustCompile(`\s+([.,!?:;/])`)
	s = reBefore.ReplaceAllString(s, "$1")

	// 2. Ensure ONE space AFTER punctuation (if missing)
	// Example: "hello,world" → "hello, world"
	reAfter := regexp.MustCompile(`([.,!?:;/])([^\s])`)
	s = reAfter.ReplaceAllString(s, "$1 $2")

	// 3. Clean up extra spaces in general
	return strings.Join(strings.Fields(s), " ")
}
