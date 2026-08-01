package sqlconnect

import (
	"API_PROJECT/internal/api/models"
	"API_PROJECT/pkg/utils"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"reflect"
	"strconv"
	"strings"
)




func GetTeacherByID(w http.ResponseWriter, id int) (models.Teacher, error) {
	db, err := ConnectDB()
	if err != nil {
		// http.Error(w, "error connecting to database", http.StatusInternalServerError)
		err = utils.ErrorHandler(err,"error retriving data")
		return models.Teacher{}, err
	}
	defer db.Close()

	var teacher models.Teacher

	err = db.QueryRow("SELECT id, first_name,last_name, email,subject,class FROM teachers WHERE id=?", id).Scan(
		&teacher.ID, &teacher.FirstName, &teacher.LastName, &teacher.Email,
		&teacher.Subject, &teacher.Class)

	if err == sql.ErrNoRows {
		// http.Error(w, "teacher not found", http.StatusNotFound)
		err = utils.ErrorHandler(err,"teacher not found")
		return models.Teacher{}, err
	} else if err != nil {
		// http.Error(w, "Database querry Erorr", http.StatusInternalServerError)
		err = utils.ErrorHandler(err,"error retriving data")
		return models.Teacher{}, err
	}
	return teacher, nil
}


func GetTeachersDBHandler(r *http.Request,teacher []models.Teacher) ([]models.Teacher, error) {
	db, err := ConnectDB()
	if err != nil {
		// http.Error(w, "error connecting to database", http.StatusInternalServerError)
		err = utils.ErrorHandler(err,"error retriving data")
		return nil, err
	}
	defer db.Close()
	query := "SELECT id,first_name,last_name,email,subject,class FROM teachers WHERE 1=1"
	var args []any

	query,args = utils.AddFilter(r,query,args)

	query = utils.AddSorting(r,query)

	rows, err := db.Query(query, args...)
	if err != nil {
		// http.Error(w, "Database query error", http.StatusInternalServerError)
		// fmt.Println(err)
		err = utils.ErrorHandler(err,"error retriving data")
		return nil, err
	}
	defer rows.Close()

	

	for rows.Next() {
		var teachers models.Teacher
		err := rows.Scan(
			&teachers.ID,
			&teachers.FirstName,
			&teachers.LastName,
			&teachers.Email,
			&teachers.Subject,
			&teachers.Class,
		)
		if err != nil {
			// http.Error(w, "Error scanning database result", http.StatusInternalServerError)
			err = utils.ErrorHandler(err,"error retriving data")
			return nil, err
		}

		teacher = append(teacher, teachers)
	}
	if err := rows.Err(); err != nil {
		err = utils.ErrorHandler(err,"error retriving data")
		return nil, err
	}
	return teacher, err
}


func AddTeacherDBHAndler(r *http.Request) ([]models.Teacher,error) {
	db, err := ConnectDB()

	if err != nil {
		err = utils.ErrorHandler(err,"error retriving data")
		return nil, err
	}
	defer db.Close()

	var newTeachers []models.Teacher

	err = json.NewDecoder(r.Body).Decode(&newTeachers)
	if err != nil {
		err = utils.ErrorHandler(err,"Invalid body request")
		return nil, err
	}

	// smt, err := db.Prepare("INSERT INTO  teachers (first_name,last_name,email,subject,class) VALUES(?,?,?,?,?)")
	smt, err := db.Prepare(GenrateInsertSqlQuery(models.Teacher{}))

	if err != nil {
		err = utils.ErrorHandler(err,"error retriving data")
		// fmt.Println(err)
		return nil, err
	}
	defer smt.Close()

	addedteacher := make([]models.Teacher,len(newTeachers))

	for i,newTeacher := range newTeachers {
		// res,err := smt.Exec(
		// 	newTeacher.FirstName,
		// 	newTeacher.LastName,
		// 	newTeacher.Email,
		// 	newTeacher.Subject,
		// 	newTeacher.Class,
		// )
		values := getStructValues(newTeacher)
			res,err := smt.Exec(
			values...
		)
		if err != nil {
			// http.Error(w,"Erorr inserting data into databse",http.StatusInternalServerError)
			err = utils.ErrorHandler(err,"erorr inserting to database")
			// fmt.Println(err)
			return nil,err
		}
		lastId,err := res.LastInsertId()
		if err != nil {
			// http.Error(w,"Erorr getting last insert id",http.StatusInternalServerError)
			return nil , utils.ErrorHandler(err,"errorr in databse ")
		}
		newTeacher.ID = int(lastId)
		addedteacher[i] = newTeacher
	}

	return addedteacher, nil
}


func UpdateteacherDBHandler(r *http.Request, id int) (models.Teacher, error) {
	var updatedTeacher models.Teacher

	err := json.NewDecoder(r.Body).Decode(&updatedTeacher)

	if err != nil {
		err = utils.ErrorHandler(err,"error Invalid requets body")
		return models.Teacher{}, err
	}

	db, err := ConnectDB()
	if err != nil {
		err = utils.ErrorHandler(err,"error retriving data")
		return models.Teacher{}, err
	}

	defer db.Close()

	var exsistingTeacherModel models.Teacher

	err = db.QueryRow("SELECT id,first_name,last_name,email,subject,class FROM teachers WHERE id = ?", id).Scan(
		&exsistingTeacherModel.ID,
		&exsistingTeacherModel.FirstName,
		&exsistingTeacherModel.LastName,
		&exsistingTeacherModel.Email,
		&exsistingTeacherModel.Subject,
		&exsistingTeacherModel.Class,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			err = utils.ErrorHandler(err,"teacher not found")
			return models.Teacher{}, err
		} else {
			err = utils.ErrorHandler(err,"error updating data")
			return models.Teacher{}, err
		}
	}

	updatedTeacher.ID = exsistingTeacherModel.ID

	_, err = db.Exec("UPDATE teachers SET first_name =  ? ,last_name = ? , email = ?, subject = ?, class = ? WHERE id = ?",
		updatedTeacher.FirstName,
		updatedTeacher.LastName,
		updatedTeacher.Email,
		updatedTeacher.Subject,
		updatedTeacher.Class,
		updatedTeacher.ID,
	)

	if err != nil {
		err = utils.ErrorHandler(err,"error updating data")
		return models.Teacher{}, err
	}
	return updatedTeacher, err
}

func PatchOneTeacherDBHandler(r *http.Request, id int) (models.Teacher,error) {
	db, err := ConnectDB()

	if err != nil {
			err = utils.ErrorHandler(err,"error retriving data")
		return models.Teacher{}, err
	}

	defer db.Close()

	var updates map[string]any

	err = json.NewDecoder(r.Body).Decode(&updates)

	if err != nil {
		log.Println(err)
			err = utils.ErrorHandler(err,"error invalid request body")
		return models.Teacher{},err
	}

	var exsitingteacher models.Teacher

	err = db.QueryRow("SELECT id,first_name,last_name,email,subject,class FROM teachers WHERE id = ? ", id).Scan(
		&exsitingteacher.ID,
		&exsitingteacher.FirstName,
		&exsitingteacher.LastName,
		&exsitingteacher.Email,
		&exsitingteacher.Subject,
		&exsitingteacher.Class,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			err = utils.ErrorHandler(err,"error teacher not found")
			return models.Teacher{},err
		} else {
				err = utils.ErrorHandler(err,"error retriving data")
			return models.Teacher{

				// for k,v := range updates {
			}, err
		}
	}

	// 	switch k {
	// 	case "first_name":
	// 		exsitingteacher.FirstName = v.(string)
	// 	case "last_name":
	// 		exsitingteacher.LastName = v.(string)
	// 	case "email":
	// 		exsitingteacher.Email = v.(string)
	// 	case "subject":
	// 		exsitingteacher.Subject = v.(string)
	// 	case "class":
	// 		exsitingteacher.Class = v.(string)
	// 	}
	// }

	// update using reflect package
	teacherVal := reflect.ValueOf(&exsitingteacher).Elem()
	teaherType := teacherVal.Type()

	for k, v := range updates {
		for i := 0; i < teacherVal.NumField(); i++ {
			// fmt.Println("k from reflect package ",k)
			field := teaherType.Field(i)
			// fmt.Println(field.Tag.Get("json"))
			if field.Tag.Get("json") == k+",omitempty" {
				if teacherVal.Field(i).CanSet() {
					teacherVal.Field(i).Set(reflect.ValueOf(v).Convert(teacherVal.Field(i).Type()))
				}
			}
		}
	}

	_, err = db.Exec("UPDATE teachers SET first_name =  ? ,last_name = ? , email = ?, subject = ?, class = ? WHERE id = ?",
		exsitingteacher.FirstName,
		exsitingteacher.LastName,
		exsitingteacher.Email,
		exsitingteacher.Subject,
		exsitingteacher.Class,
		exsitingteacher.ID,
	)
	if err != nil {
		err = utils.ErrorHandler(err,"error retriving data")
		return models.Teacher{},err
	}
	return exsitingteacher, err
}


func PatchTeachersDBHandler(r *http.Request) error {
	db, err := ConnectDB()
	if err != nil {
		err = utils.ErrorHandler(err,"error retriving data")
		return err
	}
	defer db.Close()

	var updates []map[string]any

	err = json.NewDecoder(r.Body).Decode(&updates)
	if err != nil {
			err = utils.ErrorHandler(err,"invalid requets body")
		return err
	}

	tx, err := db.Begin()
	if err != nil {
			err = utils.ErrorHandler(err,"error retriving data")
		return err
	}

	for _, update := range updates {
		idStr, ok := update["id"].(string)
		if !ok {
			tx.Rollback()
			err = utils.ErrorHandler(err,"Invalid teacher id")
			return err
		}

		id, err := strconv.Atoi(idStr)
		if err != nil {
			tx.Rollback()
			err = utils.ErrorHandler(err,"error retriving data")
			return err
		}

		var teacherFromDB models.Teacher

		err = tx.QueryRow("SELECT id, first_name, last_name, email, subject, class FROM teachers WHERE id=?", id).Scan(
			&teacherFromDB.ID,
			&teacherFromDB.FirstName,
			&teacherFromDB.LastName,
			&teacherFromDB.Email,
			&teacherFromDB.Subject,
			&teacherFromDB.Class,
		)
		if err == sql.ErrNoRows {
			tx.Rollback()
				err = utils.ErrorHandler(err,"Teacher not found")
			return err
		} else if err != nil {
			tx.Rollback()
			// http.Error(w, "Database query error", http.StatusInternalServerError)
			return err
		}

		teacherVal := reflect.ValueOf(&teacherFromDB).Elem()
		teacherType := teacherVal.Type()

		for k, v := range update {
			if k == "id" {
				continue
			}

			for i := 0; i < teacherVal.NumField(); i++ {
				field := teacherType.Field(i)
				jsonTag := field.Tag.Get("json")

				// 🔧 تم إضافة الفاصلة المفقودة
				if jsonTag == k+",omitempty" {
					fieldVal := teacherVal.Field(i)
					if fieldVal.CanSet() {
						fieldVal.Set(reflect.ValueOf(v).Convert(fieldVal.Type()))
					} else {
						tx.Rollback()
						log.Printf("Cannot convert %v to %v", v, fieldVal.Type())
						return err
					}
					// 🔧 تم إدخال الـ break داخل الـ if ليكسر اللوب بعد إيجاد الحقل
					break
				}
			}
		} // 🔧 هنا تنتهي اللوب الخاصة بالتعديلات لمدرس واحد

		// 🔧 تم إخراج tx.Exec ليُنفذ مرة واحدة لكل مدرس
		// 🔧 وتم إضافة _, err لالتقاط خطأ التنفيذ
		_, err = tx.Exec("UPDATE teachers SET first_name = ?, last_name = ?, email = ?, subject = ?, class = ? WHERE id = ?",
			teacherFromDB.FirstName,
			teacherFromDB.LastName,
			teacherFromDB.Email,
			teacherFromDB.Subject,
			teacherFromDB.Class,
			teacherFromDB.ID,
		)
		if err != nil {
			tx.Rollback()
				err = utils.ErrorHandler(err,"error retriving data")
			return err
		}

	} // هنا تنتهي اللوب الكبيرة الخاصة بكل المدرسين

	err = tx.Commit()
	if err != nil {
			err = utils.ErrorHandler(err,"error retriving data")
		return err
	}
	return nil
}


func DeleteTeacherDBHandler(id int) error {
	db, err := ConnectDB()
	if err != nil {
			err = utils.ErrorHandler(err,"error retriving data")
		return err
	}

	defer db.Close()

	result, err := db.Exec("DELETE FROM teachers WHERE id = ?", id)

	if err != nil {
		err = utils.ErrorHandler(err,"error retriving data")
		return err
	}

	rowAffected, err := result.RowsAffected()

	if err != nil {
			err = utils.ErrorHandler(err,"error retriving data")
		return err
	}

	if rowAffected == 0 {
			err = utils.ErrorHandler(err,"teacher not found")
		return err
	}
	return nil
}

func BulkDeleteDBHandler(ids []int) ([]int,error) {
	db, err := ConnectDB()
	if err != nil {
			err = utils.ErrorHandler(err,"error retriving data")
		return nil, err
	}

	defer db.Close()

	tx, err := db.Begin()
	if err != nil {
			err = utils.ErrorHandler(err,"error retriving data")
		return nil, err
	}

	stmt, err := tx.Prepare("DELETE FROM teachers WHERE id = $1")

	if err != nil {
		tx.Rollback()
			err = utils.ErrorHandler(err,"error retriving data")
		return nil, err
	}

	defer stmt.Close()

	var deletedIds []int

	for _, value := range ids {
		result, err := stmt.Exec(value)
		if err != nil {
			tx.Rollback()
			log.Println("error deleting teacher:", err)
				err = utils.ErrorHandler(err,"error retriving data")
			return nil, err
		}
		rowAffected, err := result.RowsAffected()
		if rowAffected < 1 {
			// errMsg := fmt.Sprintf("the teacher id %d not exsist ", value)
			// http.Error(w, errMsg, http.StatusNotFound)
			return nil, err
		}
		deletedIds = append(deletedIds, value)
	}

	tx.Commit()
	return deletedIds, nil
}


func GenrateInsertSqlQuery(model any) string {
	// knowing the model type may be it;s teacher or student or exac
	modelType:= reflect.TypeOf(model)

	var coulmns , placeholders string

	// loop over fields on that model
	for i := 0; i < modelType.NumField(); i++ {
		// get db tag from model
		dbTag := modelType.Field(i).Tag.Get("db")
		// print for debugging
		fmt.Println("db tag ", dbTag)
		// need the coulmns from db tags and because db tag is string we will use trimsuffex function
		dbTag = strings.TrimSuffix(dbTag,",omitempty")
		// ignoring the id becourse id is autto inceament
		if dbTag !="" && dbTag !="id" {
			if coulmns != "" {
				coulmns+=", "
				placeholders += ", "
			}
			coulmns+= dbTag
			placeholders+= "?"
		}

	}
	return fmt.Sprintf("INSERT INTO teachers (%s) VALUES (%s)",coulmns,placeholders)
}


func getStructValues(model any) []any {
	modelValue := reflect.ValueOf(model)
	modelType := reflect.TypeOf(model)
	var value []any
	for i := 0; i < modelType.NumField(); i++ {
		dbTag := modelType.Field(i).Tag.Get("db")
		if dbTag != "" && dbTag != "id,omitempty" {
			value = append(value, modelValue.Field(i).Interface())
		}
	}
	log.Println("values",value)

	return value
}