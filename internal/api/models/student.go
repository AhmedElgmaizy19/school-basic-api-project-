package models


type Studnt struct {
	Id  int `json:"id,omitempty"`
	FirstName string `json:"first_name"`
	LastName string `json:"last_name"`
	Email string `json:"email"`
	Class string `json:"class"`
}