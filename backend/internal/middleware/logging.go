package middleware

import (
	"log"
	"net/http"
	"time"
)

type statusRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.statusCode = code
	r.ResponseWriter.WriteHeader(code)
}

func RequestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		log.Printf(
			"request started method=%s path=%s remote_addr=%s",
			r.Method,
			r.URL.Path,
			r.RemoteAddr,
		)

		recorder := &statusRecorder{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		defer func() {
			log.Printf(
				"request completed method=%s path=%s status=%d duration=%s remote_addr=%s",
				r.Method,
				r.URL.Path,
				recorder.statusCode,
				time.Since(start).Round(time.Millisecond),
				r.RemoteAddr,
			)
		}()

		next.ServeHTTP(recorder, r)
	})
}
