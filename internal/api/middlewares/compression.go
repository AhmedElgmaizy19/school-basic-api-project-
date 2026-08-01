package middlewares

import (
	"compress/gzip"
	"fmt"
	"net/http"
	"strings"
)





type gzipResponseWriter struct {
	http.ResponseWriter
	writer *gzip.Writer
}


func(gr *gzipResponseWriter) Writer(b []byte) (int, error){
	return gr.writer.Write(b)
}


func Compression(next http.Handler) http.Handler {
	
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("start of compression")
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip"){
			next.ServeHTTP(w,r)
			return
		}

		w.Header().Set("Accept-Encoding", "gzip")
		gz := gzip.NewWriter(w)

		defer gz.Close()

		wrappedWriter := &gzipResponseWriter{
			ResponseWriter: w,
			writer: gz,
		}

		next.ServeHTTP(wrappedWriter,r)
		fmt.Println("end of compression")

	})
}