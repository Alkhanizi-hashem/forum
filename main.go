package main

import (
	// "database/sql"
	"fmt"
	// "log"
	"net/http"
	"os"
	"strconv"
	"text/template"
//  "github.com/mattn/go-sqlite3"
)

// var db *sql.DB

// func initDB() {
// 	var err error
// 	db, err = sql.Open("sqlite3", "./users.db")
// 	if err != nil {
// 		log.Fatal(err)
// 	}

// 	query := `CREATE TABLE IF NOT EXISTS users (
//         id INTEGER PRIMARY KEY AUTOINCREMENT,
//         name TEXT,
//         email TEXT UNIQUE,
//         password TEXT
//     )`
// 	_, err = db.Exec(query)
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	fmt.Println("Database initialized!")
// }
func path(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" && r.URL.Path != "/sign-in" {
		ErrorRender(w, 404)
		return
	}
	signinpage(w)
}
func signinpage(w http.ResponseWriter) {
	temp, err := template.ParseFiles("html/signinpage.html")
	if err != nil {
		ErrorRender(w, 500)
		return
	}
	err = temp.Execute(w, 1)
}

func homepage(w http.ResponseWriter, r *http.Request) {
	temp, err := template.ParseFiles("html/homepage.html")
	if err != nil {
		ErrorRender(w, 500)
		return
	}
	err = temp.Execute(w, 1)
}

// func registerHandler(w http.ResponseWriter, r *http.Request) {
// 	if r.Method == http.MethodPost {
// 		name := r.FormValue("name")
// 		email := r.FormValue("email")
// 		password := r.FormValue("password") // Password stored as plain text

// 		// Insert user into the database
// 		_, err := db.Exec("INSERT INTO users (name, email, password) VALUES (?, ?, ?)", name, email, password)
// 		if err != nil {
// 			http.Error(w, "Error registering user", http.StatusInternalServerError)
// 			return
// 		}
// 		fmt.Fprintf(w, "Registration successful!")
// 	}
// }

// func loginHandler(w http.ResponseWriter, r *http.Request) {
// 	if r.Method == http.MethodPost {
// 		email := r.FormValue("email")
// 		password := r.FormValue("password")

// 		// Query user from the database
// 		row := db.QueryRow("SELECT password FROM users WHERE email = ?", email)

// 		var storedPassword string
// 		err := row.Scan(&storedPassword)
// 		if err != nil {
// 			http.Error(w, "Invalid email or password", http.StatusUnauthorized)
// 			return
// 		}

// 		// Compare the passwords directly
// 		if password != storedPassword {
// 			http.Error(w, "Invalid email or password", http.StatusUnauthorized)
// 			return
// 		}

// 		fmt.Fprintf(w, "Login successful!")
// 	}
// }

func ErrorRender(w http.ResponseWriter, e int) {
	if e == 400 {
		temp, err := template.ParseFiles("EP/400.html")
		if err != nil {
			ErrorRender(w, 500)
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		temp.Execute(w, e)
	}

	if e == 404 {
		temp, err := template.ParseFiles("EP/404.html")
		if err != nil {
			ErrorRender(w, 500)
			return
		}
		w.WriteHeader(http.StatusNotFound)
		temp.Execute(w, e)
	}

	if e == 500 {
		temp, err := template.ParseFiles("EP/500.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		temp.Execute(w, e)
	}
}
func main() {
	// initDB()
	var err error
	http.HandleFunc("/", path)
	// http.HandleFunc("/login", loginHandler)
	// http.HandleFunc("/register", registerHandler) // Added route for registration
	http.HandleFunc("/homepage", homepage)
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
