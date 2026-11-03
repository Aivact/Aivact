package aivact

// Stable verification verdict codes, distinct from HTTP transport status.
const (
	StatusPassed  = 0
	StatusFailed  = 1
	StatusUnknown = 2
)

// StatusCode fails closed for an unrecognized status.
func StatusCode(status string) int {
	switch status {
	case "passed":
		return StatusPassed
	case "failed":
		return StatusFailed
	default:
		return StatusUnknown
	}
}
