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

// BulkStatusError represents a bulk operation error with an aggregated, representative status
// code and a list of underlying error messages. Handlers can use StatusCode to set the HTTP
// response status while returning the aggregated details in the body/logs.
type BulkStatusError struct {
	StatusCode int
	Errors     []string
}

func (e *BulkStatusError) Error() string {
	return fmt.Sprintf("bulk operation failed with %d error(s)", len(e.Errors))
}
