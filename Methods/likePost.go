package Methods

import "net/http"

func LikePost(w http.ResponseWriter, r *http.Request) {
	// Get post ID from URL
	postID := r.URL.Path[len("/like/"):]

	// Assuming you have a user session or some hardcoded user ID (e.g., User 1)
	userID := 1

	// Insert a like reaction into the database
	_, err := db.Exec("INSERT OR REPLACE INTO likes (user_id, post_id, reaction) VALUES (?, ?, 'like')", userID, postID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Redirect back to posts page
	http.Redirect(w, r, "/", http.StatusFound)
}
