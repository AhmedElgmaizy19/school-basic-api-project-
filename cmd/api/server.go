package main

import (
	"API_PROJECT/internal/api/middlewares"
	"API_PROJECT/internal/api/routes"
	"API_PROJECT/internal/repository/sqlconnect"
	"os"

	// "API_PROJECT/pkg/utils"
	"crypto/tls"
	"fmt"
	"log"
	"net/http"

	"github.com/joho/godotenv"
	// "time"
)




func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Errorr----->,",err)
	}
	
	_ , err  = sqlconnect.ConnectDB()

	if err != nil {
		fmt.Println("Errorr----->,",err)
	}
	cert := "cert.pem"
	key := "key.pem"


	mux := routes.Router()
	
	// rl := middlewares.NewRateLimiter(5,time.Minute)

	// go rl.ResetVistitorCount()
	
	// hppOptaion:=middlewares.HPPoptions{
	// 	CheckBody: true,
	// 	CheckQuery: true,
	// 	CheckBodyOnlyForContentType: "application/x-www-form-urlencoded",
	// 	WhiteList: []string{"name","age","sort_by"},
	// }
	

		
	// secureMux := utils.ApplayMiddelware(
	// 		mux,
	// 		middlewares.HPP(hppOptaion),
	// 		middlewares.Compression,
	// 		middlewares.SecurityHeaders,
	// 		middlewares.ResponseTime,
	// 		rl.Middleware,
	// 		middlewares.CorsOrigin,
				
	// 	)

	

	tlsConfig := &tls.Config{
		MinVersion: tls.VersionTLS12,
	}
	port := os.Getenv("SERVER_PORT")
	
	server  := &http.Server{
		Addr: port,
		TLSConfig: tlsConfig,
		Handler: middlewares.SecurityHeaders(mux),
		

	}

	fmt.Println("server listen in port 3000,")

	err = server.ListenAndServeTLS(cert,key)

	if err != nil {
		log.Fatal("err startting server, ",err)
	}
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