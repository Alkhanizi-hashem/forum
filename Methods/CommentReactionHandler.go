package Methods

import (
	"database/sql"
	"net/http"
	"strconv"
)

func CommentReactionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		cookie, err := r.Cookie("user")
		if err != nil {
			http.Error(w, "User not logged in", http.StatusUnauthorized)
			return
		}
		userID, err := strconv.Atoi(cookie.Value)
		if err != nil {
			http.Error(w, "Invalid user ID", http.StatusBadRequest)
			return
		}

		commentIDStr := r.FormValue("comment_id")
		commentID, err := strconv.Atoi(commentIDStr)
		if err != nil {
			http.Error(w, "Invalid comment ID", http.StatusBadRequest)
			return
		}

		reaction := r.FormValue("reaction") // Can be "like" or "dislike"

		// Check if the user has already reacted
		var existingReaction string
		err = db.QueryRow("SELECT reaction FROM comment_likes WHERE user_id = ? AND comment_id = ?", userID, commentID).Scan(&existingReaction)

		if err == sql.ErrNoRows {
			// No prior reaction, insert new one
			_, err = db.Exec("INSERT INTO comment_likes (user_id, comment_id, reaction) VALUES (?, ?, ?)", userID, commentID, reaction)
		} else if err == nil {
			// If already reacted, update reaction
			_, err = db.Exec("UPDATE comment_likes SET reaction = ? WHERE user_id = ? AND comment_id = ?", reaction, userID, commentID)
		}

		if err != nil {
			http.Error(w, "Failed to process reaction", http.StatusInternalServerError)
			return
		}

		// Fix: Retrieve post_id linked to this comment
		var postID int
		err = db.QueryRow("SELECT post_id FROM comments WHERE id = ?", commentID).Scan(&postID)
		if err != nil {
			http.Error(w, "Failed to retrieve post ID", http.StatusInternalServerError)
			return
		}

		// Redirect to the correct post's comment section
		http.Redirect(w, r, r.Header.Get("Referer"), http.StatusSeeOther)
	}
}
