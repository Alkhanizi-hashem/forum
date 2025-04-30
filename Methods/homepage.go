package Methods

import (
	"database/sql"
	"fmt"
	"forum/Static"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var db *sql.DB

func Homepage(w http.ResponseWriter, r *http.Request) {
	temp, err := template.ParseFiles("html/homepage.html")
	if err != nil {
		ErrorRender(w, 500, "")
		return
	}

	email := "Guest"
	userId := "0"
	name := "Guest"

	cookie, err := r.Cookie("user")
	if err == nil && cookie.Value != "" {
		userId = cookie.Value
	}

	if userId != "0" {
		tempid, err := strconv.Atoi(userId)
		if err != nil {
			fmt.Println(err)
		}
		E := db.QueryRow("SELECT email FROM users WHERE id = ?", tempid)
		E.Scan(&email)
		N := db.QueryRow("SELECT name FROM users WHERE id = ?", tempid)
		N.Scan(&name)
	}

	var rows *sql.Rows
	// Extract query parameters
	categoryID := r.URL.Query().Get("category") // Now filtering multiple categories stored as text
	filters := r.URL.Query()["filter"]          // Multiple filters allowed

	// Preserve selected filters/categories
	activeFilters := make(map[string]bool)
	for _, filter := range filters {
		activeFilters[filter] = true
	}

	if categoryID == "" {
		categoryID = "all" // Default to "All" if no category is selected
	}

	query := `
    SELECT p.id, p.title, p.content, p.category_id, u.name AS author, p.created_at,
    COALESCE((SELECT COUNT(*) FROM likes WHERE post_id = p.id AND reaction = 'like'), 0) AS like_count,
    COALESCE((SELECT COUNT(*) FROM likes WHERE post_id = p.id AND reaction = 'dislike'), 0) AS dislike_count
    FROM posts p
    JOIN users u ON p.user_id = u.id
`

	conditions := []string{}
	args := []interface{}{}

	// Apply filters
	if activeFilters["user"] {
		conditions = append(conditions, "p.user_id = ?")
		args = append(args, userId)
	}
	if activeFilters["liked"] {
		conditions = append(conditions, "p.id IN (SELECT post_id FROM likes WHERE user_id = ?)")
		args = append(args, userId)
	}

	// Apply category filter using LIKE for multi-category matching
	if categoryID != "all" {
		conditions = append(conditions, "p.category_id LIKE ?")
		args = append(args, "%"+categoryID+"%") // Matches posts with the category in comma-separated format
	}

	// Build final query
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	query += " ORDER BY p.created_at DESC"

	rows, err = db.Query(query, args...)
	if err != nil {
		fmt.Println("Error fetching posts:", err)
		ErrorRender(w, 500, "")
		return
	}
	defer rows.Close()

	// Process posts
	var posts []Static.Post
	for rows.Next() {
		var post Static.Post
		var rawPostCreatedAt time.Time
		var categoryStr string // Change category scanning from int to string

		err = rows.Scan(
			&post.ID, &post.Title, &post.Content, &categoryStr, // Scan as string
			&post.Author, &rawPostCreatedAt, &post.LikeCount, &post.DislikeCount,
		)
		if err != nil {
			fmt.Println("Error scanning post:", err)
			continue
		}

		post.CreatedAt = rawPostCreatedAt.Format("January 2, 2006 15:04")

		// Convert category string back into a slice
		post.CategoryID = strings.Split(categoryStr, ",")

		// Fetch comments for each post
		var comments []Static.Comment
		commentsRows, err := db.Query(`
            SELECT c.id, c.content, u.name AS author, c.created_at,
            COALESCE((SELECT COUNT(*) FROM comment_likes WHERE comment_id = c.id AND reaction = 'like'), 0) AS like_count,
            COALESCE((SELECT COUNT(*) FROM comment_likes WHERE comment_id = c.id AND reaction = 'dislike'), 0) AS dislike_count
            FROM comments c
            JOIN users u ON c.user_id = u.id
            WHERE c.post_id = ?
            ORDER BY c.created_at ASC
        `, post.ID)

		if err != nil {
			fmt.Println("Error fetching comments:", err)
			continue
		}
		defer commentsRows.Close()

		for commentsRows.Next() {
			var comment Static.Comment
			var rawCommentCreatedAt time.Time

			err = commentsRows.Scan(
				&comment.ID, &comment.Content, &comment.Author, &rawCommentCreatedAt,
				&comment.LikeCount, &comment.DislikeCount,
			)
			if err != nil {
				fmt.Println("Error scanning comment:", err)
				continue
			}

			comment.CreatedAt = rawCommentCreatedAt.Format("January 2, 2006 15:04")
			comments = append(comments, comment)
		}

		post.Comments = comments
		posts = append(posts, post)
	}

	data := struct {
		User           Static.User
		Posts          []Static.Post
		CategoryCounts map[int]int
		ActiveFilters  map[string]bool
		ActiveCategory string
	}{
		User:           Static.User{ID: userId, Email: email, Name: name},
		Posts:          posts,
		ActiveFilters:  activeFilters,
		ActiveCategory: categoryID,
	}
	// authenticated, userID := IsAuthenticated(r)
	// if !authenticated {
	// 	http.SetCookie(w, &http.Cookie{
	// 		Name:   "session",
	// 		Value:  "",
	// 		Path:   "/",
	// 		MaxAge: -1, // Clear cookie
	// 	})
	// 	http.Redirect(w, r, "/homepage", http.StatusSeeOther)
	// 	return
	// }
	// userID = userID
	temp.Execute(w, data)
}
