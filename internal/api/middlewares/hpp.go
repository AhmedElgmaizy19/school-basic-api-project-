package middlewares

import (
	"fmt"
	"net/http"
	"strings"
)




type HPPoptions struct {
	CheckBody bool
	CheckQuery bool
	CheckBodyOnlyForContentType string
	WhiteList []string
}


func HPP(optoions HPPoptions) func (next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Println("start of Hpp")
			if optoions.CheckBody == true && r.Method == http.MethodPost && isCorrectContentType(r,optoions.CheckBodyOnlyForContentType){
				filterBodyPrams(r,optoions.WhiteList)
			}
			if optoions.CheckQuery && r.URL.Query()!=nil{
				filterQueryParam(r,optoions.WhiteList)
			}
			next.ServeHTTP(w,r)
			fmt.Println("end of Hpp")
		})
	} 
}


func isCorrectContentType(r *http.Request,contentType string)bool {
	return strings.Contains(r.Header.Get("Content-Type"),contentType)
}

func filterBodyPrams(r *http.Request,whiteList []string) {
	err := r.ParseForm()
	if err != nil {
		fmt.Println("error parsing form ",err)
		return
	}

	for k,v := range r.Form {
		if len(v) > 1 {
			r.Form.Set(k,v[0])
		}
	if !isWhitelisted(k,whiteList){
			delete(r.Form,k)
	}
	}

	
}


func isWhitelisted(param string,whiteList []string) bool {
	for _,v:= range whiteList {
		if param == v {
			return  true
		}

	}
	return false
}


func filterQueryParam(r *http.Request,whiteList []string) {
	query :=r.URL.Query()

	for k,v := range query{
		if len(v) > 1 {
			query.Set(k,v[0])
		}

		if !isWhitelisted(k,whiteList){
			query.Del(k)
		}
	}

	r.URL.RawQuery = query.Encode()
}