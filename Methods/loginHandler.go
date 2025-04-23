package Methods

import (
	"net/http"
)

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		email := r.FormValue("email")
		password := r.FormValue("password")

		// Query user from database
		row := db.QueryRow("SELECT password FROM users WHERE email = ?", email)
		var storedPassword string
		err := row.Scan(&storedPassword)

		if err != nil || password != storedPassword {
			http.Error(w, "Invalid email or password", http.StatusUnauthorized)
			return
		}

		// Set a cookie to track logged-in user
		http.SetCookie(w, &http.Cookie{
			Name:   "user_email",
			Value:  email,
			Path:   "/",
			MaxAge: 3600, // Expires in 1 hour
		})

		http.Redirect(w, r, "/homepage", http.StatusSeeOther)
	}
}
