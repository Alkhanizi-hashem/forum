package main

import (
	"fmt"
	"forum/Methods"
	"log"
	"net/http"
	"os"
	"strconv"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	Methods.InitDB()
	// InspectDatabase("users.db")

	erro := Methods.SaveTableSchemasToFile("users.db", "schema_output.sql")
	if erro != nil {
		log.Fatalf(" Error: %v", erro)
	}
	var err error
	http.HandleFunc("/", Methods.Path)
	http.HandleFunc("/login", Methods.Login)
	http.HandleFunc("/register", Methods.Register)
	http.HandleFunc("/registerHandler", Methods.RegisterHandler)
	http.HandleFunc("/homepage", Methods.Homepage)
	http.HandleFunc("/loginhandler", Methods.LoginHandler)
	http.HandleFunc("/NewDisscution", Methods.NewDisscution)
	http.HandleFunc("/NewDisscutionHandler", Methods.NewDisscutionHandler)
	http.HandleFunc("/logout", Methods.LogoutHandler)

	http.Handle("/style/", http.StripPrefix("/style/", http.FileServer(http.Dir("style"))))

	port := 8080
	p := strconv.Itoa(port)
	fmt.Printf("server started on port %s"+"\n"+"http://localhost:%s"+"\n", p, p)
	err = http.ListenAndServe(":"+fmt.Sprint(port), nil)
	if err != nil {
		fmt.Println("error starting server: ", err)
		os.Exit(0)
	}
}
