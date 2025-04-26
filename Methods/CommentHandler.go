package Methods

import (
	"html/template"
	"net/http"
	"strconv"
)

func CommentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		// Retrieve post ID from query parameters
		postIDStr := r.URL.Query().Get("post_id")
		postID, err := strconv.Atoi(postIDStr)
		if err != nil {
			http.Error(w, "Invalid post ID", http.StatusBadRequest)
			return
		}

		// Fetch post details
		row := db.QueryRow("SELECT title, content FROM posts WHERE id = ?", postID)
		var title, content string
		err = row.Scan(&title, &content)
		if err != nil {
			http.Error(w, "Post not found", http.StatusNotFound)
			return
		}

		// Render comment page
		temp, err := template.ParseFiles("html/comment.html")
		if err != nil {
			http.Error(w, "Failed to load comment page", http.StatusInternalServerError)
			return
		}

		data := struct {
			PostID  int
			Title   string
			Content string
		}{
			PostID:  postID,
			Title:   title,
			Content: content,
		}

		temp.Execute(w, data)
		return
	}

	if r.Method == http.MethodPost {
		// Retrieve post ID and user ID from form values
		postIDStr := r.FormValue("post_id")
		cookie, err := r.Cookie("user")
		if err != nil {
			http.Error(w, "User not logged in", http.StatusUnauthorized)
			return
		}
		userID, err := strconv.Atoi(cookie.Value)
		userIDStr := cookie.Value
		if err != nil {
			http.Error(w, "Invalid user ID", http.StatusBadRequest)
			return
		}
		content := r.FormValue("content")

		if postIDStr == "" || userIDStr == "" || content == "" {
			http.Error(w, "Missing required fields", http.StatusBadRequest)
			return
		}

		postID, err := strconv.Atoi(postIDStr)
		if err != nil {
			http.Error(w, "Invalid post ID format", http.StatusBadRequest)
			return
		}

		userID, err = strconv.Atoi(userIDStr)
		if err != nil {
			http.Error(w, "Invalid user ID format", http.StatusBadRequest)
			return
		}

		// Insert comment into the database
		_, err = db.Exec("INSERT INTO comments (user_id, post_id, content) VALUES (?, ?, ?)", userID, postID, content)
		if err != nil {
			http.Error(w, "Failed to submit comment", http.StatusInternalServerError)
			return
		}

		// Redirect back to the comment section of the post
		http.Redirect(w, r, "/homepage", http.StatusSeeOther)
	}
}
