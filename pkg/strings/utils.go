package strings

import "strings"

// Trim removes leading and trailing whitespace
func Trim(s string) string {
	return strings.TrimSpace(s)
}

// Contains checks if substr exists in s
func Contains(s, substr string) bool {
	return strings.Contains(s, substr)
}

// ToUpper converts string to uppercase
func ToUpper(s string) string {
	return strings.ToUpper(s)
}
