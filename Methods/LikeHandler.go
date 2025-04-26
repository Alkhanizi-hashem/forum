package Methods

import (
	"database/sql"
	"net/http"
	"strconv"
)

func ReactionHandler(w http.ResponseWriter, r *http.Request) {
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

		postIDStr := r.FormValue("post_id")
		postID, err := strconv.Atoi(postIDStr)
		if err != nil {
			http.Error(w, "Invalid post ID", http.StatusBadRequest)
			return
		}

		reaction := r.FormValue("reaction") // Can be "like" or "dislike"

		// Check if the user has already reacted to the post
		var existingReaction string
		err = db.QueryRow("SELECT reaction FROM likes WHERE user_id = ? AND post_id = ?", userID, postID).Scan(&existingReaction)

		if err == sql.ErrNoRows {
			// No prior reaction, insert new one
			_, err = db.Exec("INSERT INTO likes (user_id, post_id, reaction) VALUES (?, ?, ?)", userID, postID, reaction)
		} else if err == nil {
			// If already reacted, update reaction
			_, err = db.Exec("UPDATE likes SET reaction = ? WHERE user_id = ? AND post_id = ?", reaction, userID, postID)
		}

		if err != nil {
			http.Error(w, "Failed to process reaction", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/homepage", http.StatusSeeOther)
	}
}
