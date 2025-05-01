package Methods

import (
	"html/template"
	"net/http"
	"strconv"
	"strings"
)

func CommentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		postIDStr := r.URL.Query().Get("post_id")
		postID, err := strconv.Atoi(postIDStr)
		if err != nil {
			ErrorRender(w, 400, "invalid post id")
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
			ErrorRender(w, 400, "User not logged in.")
			return
		}
		userID, err := strconv.Atoi(cookie.Value)
		userIDStr := cookie.Value
		if err != nil {
			ErrorRender(w, 400, "Invalid user id")
			return
		}
		content := r.FormValue("content")
		if !CheckPrintable(content) {
			ErrorRender(w, 400, "Invalid character detected.")
		}
		if postIDStr == "" || userIDStr == "" || content == "" {
			ErrorRender(w, 400, "Invalid or empty cookie field/s.")
			return
		}

		postID, err := strconv.Atoi(postIDStr)
		if err != nil {
			ErrorRender(w, 400, "Invalid Post ID format.")
			return
		}

		userID, err = strconv.Atoi(userIDStr)
		if err != nil {
			ErrorRender(w, 400, "Invalid User ID format.")
			return
		}

		if len(content) > 256 {
			ErrorRender(w, 400, "Comment too long.")
			return
		}
		if strings.TrimSpace(content) == "" {
			ErrorRender(w, 400, "Comment is full of spaces.")
			return
		}
		// Insert comment into the database
		_, err = db.Exec("INSERT INTO comments (user_id, post_id, content) VALUES (?, ?, ?)", userID, postID, content)
		if err != nil {
			ErrorRender(w, 500, "Faild to insert into database.")
			return
		}

		// Redirect back to the comment section of the post
		http.Redirect(w, r, "/homepage", http.StatusSeeOther)
	} else {
		ErrorRender(w, 404, "Invalid user")
	}
}
