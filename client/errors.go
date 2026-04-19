package client

import (
	"errors"
	"fmt"
)

type ApiError struct {
	StatusCode int
	URL        string
}

func (e *ApiError) Error() string {
	return fmt.Sprintf("API error status code: %d, message: %s", e.StatusCode, e.URL)
}

func IsNotFound(err error) bool {
	var apiErr *ApiError
	return errors.As(err, &apiErr) && apiErr.StatusCode == 404
}
