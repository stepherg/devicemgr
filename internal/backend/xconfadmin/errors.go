package xconfadmin

import "fmt"

// HTTPStatusError represents an upstream HTTP error with status code and body
type HTTPStatusError struct {
	StatusCode int
	Body       string
}

func (e *HTTPStatusError) Error() string {
	return fmt.Sprintf("upstream http error: status=%d body=%s", e.StatusCode, e.Body)
}
