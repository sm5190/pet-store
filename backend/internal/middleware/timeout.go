package middleware

import (
	"net/http"
	"time"
)

func Timeout(duration time.Duration, next http.Handler) http.Handler {
	return http.TimeoutHandler(next, duration, `{"errors":[{"message":"request timed out"}]}`)
}
