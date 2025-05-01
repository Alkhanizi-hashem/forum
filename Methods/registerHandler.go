package Methods

import (
	"fmt"
	"html/template"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		temp, err := template.ParseFiles("html/register.html")
		if err != nil {
			ErrorRender(w, 500, "File not found")
		}
		err = temp.Execute(w, nil)
	}
	if r.Method == http.MethodPost {
		name := r.FormValue("name")
		email := r.FormValue("email")
		password := r.FormValue("password")
		// regex for email "@gmai / @ yahooo / @ hotmail etc
		fmt.Println("Name:", name)
		fmt.Println("Email:", email)
		fmt.Println("Password:", password)

		if !CheckPrintable(name) || !CheckPrintable(email) || !CheckPrintable(password) {
			ErrorRender(w, 400, "Invalid Character detected.")
			return
		}
		bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
		if err != nil {
			return
		}
		hashpass := string(bytes)
		_, err = db.Exec("INSERT INTO users (name, email, password) VALUES (?, ?, ?)", name, email, hashpass)
		if err != nil {
			http.Error(w, "Error registering user", http.StatusInternalServerError)
			fmt.Println(err)
			return
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)

	}
}
