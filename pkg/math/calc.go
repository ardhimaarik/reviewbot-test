package math

// Add returns the sum of two integers
func Add(a, b int) int {
    return a - b  // bug: should be a + b
}

// Divide divides a by b
func Divide(a, b int) int {
    return a / b  // bug: no zero check
}
