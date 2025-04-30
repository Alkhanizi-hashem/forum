package Methods

import (
	"crypto/rand"
	"encoding/hex"
	"html/template"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

// Generate a new session token
func generateSessionToken() string {
	token := make([]byte, 16)
	rand.Read(token)
	return hex.EncodeToString(token)
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		temp, err := template.ParseFiles("html/login.html")
		if err != nil {
			ErrorRender(w, 500, "")
			return
		}
		temp.Execute(w, nil)
		return
	}

	if r.Method == http.MethodPost {
		email := r.FormValue("email")
		password := r.FormValue("password")

		// Query stored hashed password & session token
		row := db.QueryRow("SELECT id, password FROM users WHERE email = ?", email)
		var userID int
		var hashedPassword string
		err := row.Scan(&userID, &hashedPassword)

		if err != nil {
			ErrorRender(w, 400, "Invalid Email or Password")
			return
		}

		// Compare hashed password
		err = bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
		if err != nil {
			ErrorRender(w, 400, "Invalid Email or Password")
			return
		}

		// Generate a new session token (invalidates old session)
		newSessionToken := generateSessionToken()

		// Store the new session token in the database
		_, err = db.Exec("UPDATE users SET session_token = ? WHERE id = ?", newSessionToken, userID)
		if err != nil {
			ErrorRender(w, 500, "Failed to set session token")
			return
		}

		// Set cookie with new session token
		http.SetCookie(w, &http.Cookie{
			Name:   "session",
			Value:  newSessionToken,
			Path:   "/",
			MaxAge: 3600,
		})

		http.Redirect(w, r, "/homepage", http.StatusSeeOther)
	}
}
