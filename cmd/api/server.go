package main

import (
	"fmt"
	"log"
	"net/http"
)




func main() {
	http.HandleFunc("/",routeHandler)

	http.HandleFunc("/teacher/",teacherHandeler )

	http.HandleFunc("/students/",studentHandler)

	http.HandleFunc("/execs/",execsHandler)


	port := ":3000"

	fmt.Println("server listen in port,",port)

	err := http.ListenAndServe(port,nil)

	if err != nil {
		log.Fatal("err startting server, ",err)
	}
}




func routeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello root route\n")
}


func teacherHandeler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w,"Hello teacher")

	

		switch r.Method {
		case http.MethodGet:
			fmt.Fprintf(w, "Hello GET method on teachers route\n")
			fmt.Println("Query map, ",r.URL.Query())

			// 1. استخراج قيمة "sort_by"
			sortBy := r.URL.Query().Get("sort_by") // النتيجة: "email"

			// 2. استخراج قيمة "sort_order"
			sortOrder := r.URL.Query().Get("sort_order") // النتيجة: "asc"

			if sortOrder == "" {
				sortOrder = "desc"
			}

			// 3. محاولة استخراج مفتاح غير موجود (مثلاً "key")
			randomKey := r.URL.Query().Get("key") // النتيجة: "" (نص فارغ)

			fmt.Printf("Sort By: %v, Sort Order: %v, Random Key: %v\n", sortBy, sortOrder, randomKey)

			
			return // الخروج من الدالة بعد التعامل مع الطلب
		case http.MethodPost:

			fmt.Fprintf(w, "Hello POST method on teachers route\n")
			return
		case http.MethodPut:
			fmt.Fprintf(w, "Hello PUT method on teachers route\n")
			return
		case http.MethodPatch:
			fmt.Fprintf(w, "Hello PATCH method on teachers route\n")
			return
		case http.MethodDelete:
			fmt.Fprintf(w, "Hello DELETE method on teachers route\n")
			return
		default:
			// Fallback: إذا جاء طلب بـ Method غير مدعوم
			fmt.Fprintf(w, "Method not allowed\n")
		}
}




func studentHandler(w http.ResponseWriter,r *http.Request) {
		fmt.Fprintf(w,"Hello students")
}


func execsHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w,"Hello students")
}











// package main

// import (
	
// "crypto/tls"
// "fmt"
// "log"
// "net/http"

// "golang.org/x/net/http2"

// )



// func main() {


// 	http.HandleFunc("/orders", func(w http.ResponseWriter, r *http.Request){
// 		logRequestDetails(r)
// 		fmt.Fprintf(w,"handelling orders")
// 	})




// 	// load certficate
// 	cert := "cert.pem"
// 	key := "key.pem"

// 	// TLS configration

// 	tlsConfig := &tls.Config{
// 		MinVersion: tls.VersionTLS12,
// 	}

// 	port:= 3000

	
// 	// creat custom server

// 	server := &http.Server{
// 		Addr: fmt.Sprintf(":%d",port),
// 		Handler: nil,
// 		TLSConfig: tlsConfig,
// 	}

// 	// enable http2
// 	http2.ConfigureServer(server,&http2.Server{})

	

// 	fmt.Println("server running of port ",port)


// 	err := server.ListenAndServeTLS(cert,key)
// 	if err!=nil{
// 		log.Fatal("couldn't sart server ",err)
// 	}


// 	// http 1.1 server without tls

// 	// err := http.ListenAndServe(fmt.Sprintf(":%d",port),nil)
// 	// if err!=nil{
// 	// 	log.Fatal("couldn't sart server ",err)
// 	// }


// }




// func logRequestDetails(r *http.Request) {
// 	httpVersion := r.Proto

// 	fmt.Println("Revived request http Version ",httpVersion)

// 	if r.TLS !=nil {
// 		tlsversion := getTlsVersion(r.TLS.Version)
// 		fmt.Println("Revived request Tls Version ",tlsversion)
// 	}
// }

// func getTlsVersion(version uint16) string {
// 	switch version {
// 	case tls.VersionTLS10:
// 		return "Tls version 10"
// 	case tls.VersionTLS11:
// 		return "Tls version 1.1"
// 	case tls.VersionTLS12:
// 		return "Tls version 1.2"
// 	case tls.VersionTLS13:
// 		return "Tls version 1.3"
	
// 	}
// 	return ""
// }