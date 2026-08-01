package routes

import (
	"net/http"
	"API_PROJECT/internal/api/handler"
)



func Router() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/",handler.RouteHandler)
	mux.HandleFunc("POST /teachers/",handler.AddTeacherHandler)
	mux.HandleFunc("GET /teachers/",handler.GetTeachersHandler)
	mux.HandleFunc("GET /teachers/{id}",handler.GetOneTeacherHandler)
	mux.HandleFunc("PATCH /teachers/{id}",handler.PatchOneTeacherHandler)
	mux.HandleFunc("DELETE /teachers/{id}",handler.DeleteTeacherHandler)
	mux.HandleFunc("DELETE /teachers",handler.DeleteTeachersHandles)

	mux.HandleFunc("/studnets/",handler.StudentHandler)
	mux.HandleFunc("/execes/",handler.ExecsHandler)

	return mux
}