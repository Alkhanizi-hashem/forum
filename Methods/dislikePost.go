package Methods

import "net/http"

// Route for disliking a post
func DislikePost(w http.ResponseWriter, r *http.Request) {
	// Get post ID from URL
	postID := r.URL.Path[len("/dislike/"):]

	// Assuming you have a user session or some hardcoded user ID (e.g., User 1)
	userID := 1

	// Insert a dislike reaction into the database
	_, err := db.Exec("INSERT OR REPLACE INTO likes (user_id, post_id, reaction) VALUES (?, ?, 'dislike')", userID, postID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Redirect back to posts page
	http.Redirect(w, r, "/", http.StatusFound)
}
