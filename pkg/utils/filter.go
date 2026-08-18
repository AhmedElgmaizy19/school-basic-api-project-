package utils

import (
	"API_PROJECT/internal/api/models"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
)





func AddFilter(r *http.Request,query string,args[]any)(string,[]any) {
	params := map[string]string {
		"first_name":"first_name",
		"last_name":"last_name",
		"email":"email",
		"subject":"subject",
		"class":"class",
	}

	for param,dbField := range params {
		value := r.URL.Query().Get(param)
		if value != "" {
			query += " AND " + dbField + " = ?"
			args = append(args, value)
		}
		
	}

	return query,args
}


func AddSorting(r *http.Request,query string,) string {
		sortedParams:=r.URL.Query()["sort_by"]
		fmt.Println(sortedParams)
	if len(sortedParams) > 0 {
		query+=" ORDER BY"
		for i,params := range sortedParams {
			parts := strings.Split(params, ":")
			fmt.Println(parts)
			if len(parts)!=2 {
				continue
			}

			field,Order:= parts[0],parts[1]
			fmt.Println(field,Order)
			 
			if IsValidSortedField(field) || IsValidOrder(Order) {
				continue
			}
			if i > 0 {
				query += ","
			}

			query += " "  + field + " " + Order

		}	
	}
	return  query
}

func IsValidOrder(order string) bool {
	return order == "ASC" || order == "DESC"
}

func IsValidSortedField(field string) bool {
	fieldlitriels := map[string]bool {
		"first_name":true,
		"last_name":true,
		"class": true,
		"subject":true,
	}
	return fieldlitriels[field]
}




func GetFieldNames() []string {
	val := reflect.TypeOf(models.Teacher{})

	fields := []string{}
	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)
		jsonTag := field.Tag.Get("json")
		jsonTag = strings.TrimSuffix(jsonTag, ",omitempty")
		fields = append(fields, jsonTag)
	}
	return fields
}



func CheckBlankFeilds(teacher models.Teacher) error {
	val := reflect.ValueOf(teacher)
	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)
		if field.Kind() == reflect.String && field.String() == "" {
			return errors.New("all fields are required")
		}
	}
	return nil
}