package sqlconnect

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

func ConnectDB() (*sql.DB, error) {
	db_user:= os.Getenv("DB_USER")
	db_name := os.Getenv("DB_NAME")
	db_passwprd := os.Getenv("DB_PASSWORD")
	db_host:= os.Getenv("DB_HOST")
	db_port:=os.Getenv("DB_PORT")

	fmt.Println("trying to connect to db")
	
	connectionString := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s",db_user,db_passwprd,db_host,db_port,db_name)
	db , err := sql.Open("mysql",connectionString)
	if err != nil {
		return nil, err
	}
	fmt.Println("connected to db")
	return  db,err
}