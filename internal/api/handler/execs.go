package handler

import (
	"fmt"
	"net/http"
)




func ExecsHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w,"Hello students")
}


