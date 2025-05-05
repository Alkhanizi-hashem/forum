package Methods

import (
	"database/sql"
	"net/http"
	"strconv"
)

func ReactionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	// Step 1: Validate user session
	userCookie, err1 := r.Cookie("user")
	tokenCookie, err2 := r.Cookie("session_token")
	if err1 != nil || err2 != nil || userCookie.Value == "" || tokenCookie.Value == "" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	userID, err := strconv.Atoi(userCookie.Value)
	if err != nil {
		ErrorRender(w, 400, "Invalid user ID")
		return
	}

	var storedToken string
	err = db.QueryRow("SELECT session_token FROM users WHERE id = ?", userID).Scan(&storedToken)
	if err != nil || storedToken != tokenCookie.Value {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Step 2: Validate reaction input
	reaction := r.FormValue("reaction")
	if reaction != "like" && reaction != "dislike" {
		ErrorRender(w, 400, "Invalid reaction type")
		return
	}

	// Step 3: Get post ID
	postIDStr := r.FormValue("post_id")
	postID, err := strconv.Atoi(postIDStr)
	if err != nil {
		ErrorRender(w, 400, "Invalid Post ID")
		return
	}

	// Step 4: Check for existing reaction
	var existingReaction string
	err = db.QueryRow("SELECT reaction FROM likes WHERE user_id = ? AND post_id = ?", userID, postID).Scan(&existingReaction)

	if err == sql.ErrNoRows {
		// No previous reaction → insert new
		_, err = db.Exec("INSERT INTO likes (user_id, post_id, reaction) VALUES (?, ?, ?)", userID, postID, reaction)
	} else if err == nil {
		if existingReaction == reaction {
			// Same reaction → remove it (toggle off)
			_, err = db.Exec("DELETE FROM likes WHERE user_id = ? AND post_id = ?", userID, postID)
		} else {
			// Different reaction → update it
			_, err = db.Exec("UPDATE likes SET reaction = ? WHERE user_id = ? AND post_id = ?", reaction, userID, postID)
		}
	}

	if err != nil {
		ErrorRender(w, 500, "Failed to process reaction")
		return
	}

	http.Redirect(w, r, "/homepage", http.StatusSeeOther)
}
