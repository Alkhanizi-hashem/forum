package Methods

import (
	"database/sql"
	"html/template"
	"net/http"
)

var db *sql.DB

func GetPosts(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT p.id, p.title, p.content, u.name FROM posts p JOIN users u ON p.user_id = u.id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	posts := []struct {
		ID      int
		Title   string
		Content string
		Author  string
	}{}

	for rows.Next() {
		var p struct {
			ID      int
			Title   string
			Content string
			Author  string
		}
		err := rows.Scan(&p.ID, &p.Title, &p.Content, &p.Author)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		posts = append(posts, p)
	}

	// Render HTML template with posts
	tmpl, err := template.ParseFiles("posts.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, posts)
}
