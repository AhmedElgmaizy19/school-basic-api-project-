package middlewares

import (
	"fmt"
	"net/http"
	"slices"
)



	var allowedOrigins []string = []string{
		"https://localhost:3000",
	}

func isOriginAllowed(origin string) bool {
	return slices.Contains(allowedOrigins, origin)
}



func CorsOrigin(next http.Handler) http.Handler {
	
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("start of cors")
		origin:= r.Header.Get("Origin")

		if isOriginAllowed(origin) {
			w.Header().Set("Access-Control-Allow-Origin",origin)
		}else if origin!= "" {
			http.Error(w,"Not allowed by cors",http.StatusForbidden)
			return 
		}

		if r.Method == http.MethodOptions {
			return
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Expose-Headers", "Authorization")
		w.Header().Set("Access-Control-Max-Age", "3600") // 60 دقيقة للـ Preflight cache


		next.ServeHTTP(w,r)
		fmt.Println("end of cors")
	})
}