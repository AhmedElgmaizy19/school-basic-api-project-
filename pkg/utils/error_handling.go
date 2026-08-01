package utils

import (
	"fmt"
	"log"
	"os"
)



func ErrorHandler(err error,Msg string) error{
	errLoger := log.New(os.Stderr, "ERORR: ",log.Ldate|log.Ltime|log.Lshortfile)
	errLoger.Println(Msg,err)
	return fmt.Errorf("%s", Msg)
}