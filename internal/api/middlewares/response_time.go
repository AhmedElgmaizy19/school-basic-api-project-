package middlewares

import (
	"fmt"
	"net/http"
	"time"
)



type responseWriter struct {
	http.ResponseWriter
	status int

}

func (rw *responseWriter ) writeHarder(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}


func ResponseTime(next http.Handler ) http.Handler {
	
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("start of response time")
		start := time.Now()

		wrappedWriter := &responseWriter{
			ResponseWriter: w,
			status: http.StatusOK,
		}



		next.ServeHTTP(wrappedWriter,r)

		duration := time.Since(start)
		fmt.Printf("Method: %s, URL: %s, Status: %d, Duration: %s\n", 
			r.Method, r.URL.Path, wrappedWriter.status, duration.String())
		fmt.Println("end of response time")
	})
}
