package utils

import (
	"fmt"
	"net/http"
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

