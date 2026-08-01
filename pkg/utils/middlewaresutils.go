package utils

import "net/http"




type middleware  func(http.Handler) http.Handler

func ApplayMiddelware(handler http.Handler, middlwares ...middleware) http.Handler {
	for _, middlware := range middlwares {
		handler = middlware(handler)
	}
	return handler
}
