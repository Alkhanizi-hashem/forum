package Methods

import (
	"html/template"
	"log"
	"net/http"
	"strconv"
)

func NewDisscutionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		temp, err := template.ParseFiles("html/newDiscussion.html")
		if err != nil {
			ErrorRender(w, 500)
		}
		err = temp.Execute(w, nil)
	}
	if r.Method == http.MethodPost {
		title := r.FormValue("title")
		content := r.FormValue("content")
		category := r.FormValue("category") // Fixed name typo

		// Retrieve user ID from cookie
		cookie, err := r.Cookie("user")
		if err != nil {
			http.Error(w, "User not logged in", http.StatusUnauthorized)
			return
		}

		userid := cookie.Value
		id, err := strconv.Atoi(userid)
		if err != nil {
			http.Error(w, "Invalid user ID", http.StatusInternalServerError)
			return
		}

		// Insert post into database
		_, err = db.Exec("INSERT INTO posts (user_id, category_id, title, content, created_at) VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP)", id, category, title, content)
		if err != nil {
			log.Println("Database insert error:", err)
			http.Error(w, "Failed to save post", http.StatusInternalServerError)
			return
		}

		// Redirect to homepage
		http.Redirect(w, r, "/homepage", http.StatusSeeOther)
	}
}
