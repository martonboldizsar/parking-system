package postgres

import "strconv"

// itoa converts an integer to its decimal string representation.
// Used for building dynamic SQL query parameter placeholders ($1, $2, …).
func itoa(n int) string {
	return strconv.Itoa(n)
}
