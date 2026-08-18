package handler

import (
	"API_PROJECT/internal/api/models"
	"API_PROJECT/internal/repository/sqlconnect"
	"API_PROJECT/pkg/utils"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	// "time"
)





var (
	teachers = make(map[int]models.Teacher)
	mutex  sync.Mutex

)

func GetOneTeacherHandler(w http.ResponseWriter,r *http.Request){
	
	stringId := r.PathValue("id")
	if stringId != "" {
		id,err:= strconv.Atoi(stringId)

		if err != nil {
			fmt.Println("error converting str to int")
			return
		}

		teacher, err := sqlconnect.GetTeacherByID(w, id)
		if err == nil {
			return
		}
		

		w.Header().Set("Content-Type","application/json")
		json.NewEncoder(w).Encode(teacher)
		return


	}


}



func GetTeachersHandler(w http.ResponseWriter,r *http.Request){
	var teachers []models.Teacher

	teacherList, err := sqlconnect.GetTeachersDBHandler(r,teachers)
	if err!=nil {
		return 
	}

	response := struct {
		Status string    `json:"status"`
		Count  int       `json:"count"`
		Data   []models.Teacher `json:"data"`
	}{
		Status: "success",
		Count:  len(teacherList), // طول الـ Slice بعد الفلترة
		Data:   teacherList,      // البيانات نفسها
	}

	// بنظبط الهيدر ونرد بالـ JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}


func AddTeacherHandler(w http.ResponseWriter,r *http.Request ) {
	mutex.Lock()
	defer mutex.Unlock()


	fields := utils.GetFieldNames()

	allowedField := map[string]struct{}{}

	for _, field := range fields {
		allowedField[field] = struct{}{}

	
	}

	body ,err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error reading request body", http.StatusBadRequest)
		return
	}

	defer r.Body.Close()

	rawTeacher :=[]map[string]interface{}{}
	err = json.Unmarshal(body,&rawTeacher)
	if err != nil {
		http.Error(w, "Error unmarshaling request body", http.StatusBadRequest)
		return
	}


	newTeacher := []models.Teacher{}
	err = json.Unmarshal(body,&newTeacher)
	if err != nil {
		http.Error(w, "Error unmarshaling request body", http.StatusBadRequest)
		return
	}

	for _,rawteacher := range rawTeacher {
		for  key :=  range rawteacher {
				if _,ok := allowedField[key]; !ok {
					http.Error(w, "Invalid field: "+key, http.StatusBadRequest)
					return
				}
		}
	}


	addedteacher, err := sqlconnect.AddTeacherDBHAndler(r)
	if err !=nil {
		return
	}

	for _,teacher := range addedteacher  {
		// if teacher.FirstName == "" || teacher.LastName == "" || teacher.Email == "" || teacher.Subject == "" || teacher.Class == "" {
		// 	http.Error(w, "Missing required fields", http.StatusBadRequest)
		// 	return
		// } 

		err := utils.CheckBlankFeilds(teacher)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

	}		

		
	response := struct{
		Status string `json:"status"`
		Count int `json:"count"`
		Data []models.Teacher`json:"data"`
	}{
		Status: "succsess",
		Count: len(addedteacher),
		Data: addedteacher,
	}
	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}





func UpdateTeacherHandler(w http.ResponseWriter,r *http.Request) {
	idString := strings.TrimPrefix(r.URL.Path,"/teachers/")
	// fmt.Println(path)
	// idString := strings.TrimSuffix(path,"/")
	// fmt.Println(idString)
	id,err := strconv.Atoi(idString)
	if err != nil {
		log.Println(id)
		http.Error(w,"invalid teacher id",http.StatusBadRequest)
		return
	}

	updatedTeacher, err := sqlconnect.UpdateteacherDBHandler(r,id)
	if err!=nil  {
		return
	}

	w.Header().Set("Content-Type","Application/json")
	json.NewEncoder(w).Encode(updatedTeacher)

}

func PatchOneTeacherHandler(w http.ResponseWriter , r *http.Request) {
	idString:= r.PathValue("id")
	
	id,err := strconv.Atoi(idString)
	if err != nil {
		log.Println(id)
		http.Error(w,"invalid teacher id",http.StatusBadRequest)
		return
	}

	exsitingteacher, err := sqlconnect.PatchOneTeacherDBHandler(r, id)
	if err!=nil {
		log.Println(err)
		return
	}

	w.Header().Set("Content-Type","Application/json")
	json.NewEncoder(w).Encode(exsitingteacher)
}



func PatchTeachersHandler(w http.ResponseWriter, r *http.Request) {
    err := sqlconnect.PatchTeachersDBHandler(r)
    if err != nil{
    	return
    }
    w.WriteHeader(http.StatusNoContent) // 204 No Content
}


func DeleteTeacherHandler(w http.ResponseWriter, r *http.Request) {
	idString := r.PathValue("id")
	id,err := strconv.Atoi(idString)
	if err != nil {
		http.Error(w,"ivalid teacher id ",http.StatusBadRequest)
		return
	}

	err = sqlconnect.DeleteTeacherDBHandler(id)

	if err!=nil {
		return
	}

	w.Header().Set("Content-Type","Application/json")
	response := struct {
        Status string `json:"status"`
        ID     int    `json:"id"`
		
    }{
        Status: "Teacher successfully deleted",
        ID:     id,
    }

	json.NewEncoder(w).Encode(response)



}



func DeleteTeachersHandles(w http.ResponseWriter, r *http.Request) {
	
	var ids []int

	err := json.NewDecoder(r.Body).Decode(&ids)
	if err != nil {
        log.Println("Error:", err)
        http.Error(w, "invalid request payload", http.StatusBadRequest)
        return
    }

	deletedIds, err := sqlconnect.BulkDeleteDBHandler(ids)
	if err!=nil {
		return
	}


	
w.Header().Set("Content-Type", "application/json")
    
    // إنشاء Struct سريع (Anonymous) للرد
    response := struct {
        Status     string `json:"status"`
        DeletedIDs []int  `json:"deleted_ids"`
    }{
        Status:     "success",
        DeletedIDs: deletedIds,
    }

    json.NewEncoder(w).Encode(response)
}





