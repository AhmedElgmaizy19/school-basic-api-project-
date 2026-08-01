package handler

import (
	"fmt"
	"net/http"
)




func RouteHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello root route\n")
}

