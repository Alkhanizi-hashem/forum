package Methods

import (
	"fmt"
	"html/template"
	"net/http"
)

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		temp, err := template.ParseFiles("html/login.html")
		if err != nil {
			ErrorRender(w, 500)
			return
		}
		temp.Execute(w, nil) 
		return
	}

	if r.Method == http.MethodPost {
		email := r.FormValue("email")
		password := r.FormValue("password")

		// Query stored password from database
		row := db.QueryRow("SELECT id, password FROM users WHERE email = ?", email)
		var userID int
		var storedPassword string
		err := row.Scan(&userID, &storedPassword)

		if err != nil || password != storedPassword {
			http.Error(w, "Invalid email or password", http.StatusUnauthorized)
			return
		}

		// Set login cookie
		http.SetCookie(w, &http.Cookie{
			Name:   "user",
			Value:  fmt.Sprintf("%d", userID),
			Path:   "/",
			MaxAge: 3600, // Cookie expires in 1 hour
		})

		http.Redirect(w, r, "/homepage", http.StatusSeeOther)
	}
}
