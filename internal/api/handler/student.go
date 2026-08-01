package handler

import (
	"fmt"
	"net/http"
)




func StudentHandler(w http.ResponseWriter,r *http.Request) {
		fmt.Fprintf(w,"Hello students")
}