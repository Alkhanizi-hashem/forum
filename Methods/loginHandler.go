package Methods

import (
	"fmt"
	"net/http"
)

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		email := r.FormValue("email")
		password := r.FormValue("password")

		row := db.QueryRow("SELECT password FROM users WHERE email = ?", email)
		var storedPassword string
		err := row.Scan(&storedPassword)

		if err != nil || password != storedPassword {
			http.Error(w, "Invalid email or password", http.StatusUnauthorized)
			return
		}
		var userID int
		err = db.QueryRow("SELECT id FROM users WHERE email = ?", email).Scan(&userID)
		if err != nil{
			http.Error(w,"User ID not found", http.StatusInternalServerError)
			return
		}
		http.SetCookie(w, &http.Cookie{
			Name:   "user",
			Value:  fmt.Sprintf("%d", userID),
			Path:   "/",
			MaxAge: 3600,
		})

		http.Redirect(w, r, "/homepage", http.StatusSeeOther)
	}
}
