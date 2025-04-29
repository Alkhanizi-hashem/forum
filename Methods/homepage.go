package Methods

import (
	"database/sql"
	"fmt"
	"forum/Static"
	"html/template"
	"net/http"
	"strconv"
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
	categoryID := r.URL.Query().Get("category")

	query := `
		SELECT p.id, p.title, p.content, p.category_id, u.name AS author, p.created_at,
		COALESCE((SELECT COUNT(*) FROM likes WHERE post_id = p.id AND reaction = 'like'), 0) AS like_count,
		COALESCE((SELECT COUNT(*) FROM likes WHERE post_id = p.id AND reaction = 'dislike'), 0) AS dislike_count
		FROM posts p
		JOIN users u ON p.user_id = u.id
	`

	if categoryID != "" && categoryID != "all" {
		query += " WHERE p.category_id = ? ORDER BY p.created_at DESC"
		rows, err = db.Query(query, categoryID)
	} else {
		query += " ORDER BY p.created_at DESC"
		rows, err = db.Query(query)
	}

	if err != nil {
		fmt.Println("Error fetching posts:", err)
		http.Error(w, "Failed to load posts", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var posts []Static.Post

	for rows.Next() {
		var post Static.Post
		var rawPostCreatedAt time.Time // Temporary time holder

		err = rows.Scan(
			&post.ID,
			&post.Title,
			&post.Content,
			&post.CategoryID,
			&post.Author,
			&rawPostCreatedAt,
			&post.LikeCount,
			&post.DislikeCount,
		)
		if err != nil {
			fmt.Println("Error scanning post:", err)
			continue
		}

		// Format Post CreatedAt
		post.CreatedAt = rawPostCreatedAt.Format("January 2, 2006 15:04")

		// Fetch comments for each post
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

		var comments []Static.Comment
		for commentsRows.Next() {
			var comment Static.Comment
			var rawCommentCreatedAt time.Time

			err = commentsRows.Scan(
				&comment.ID,
				&comment.Content,
				&comment.Author,
				&rawCommentCreatedAt,
				&comment.LikeCount,
				&comment.DislikeCount,
			)
			if err != nil {
				fmt.Println("Error scanning comment:", err)
				continue
			}

			// Format Comment CreatedAt
			comment.CreatedAt = rawCommentCreatedAt.Format("January 2, 2006 15:04")

			comments = append(comments, comment)
		}

		post.Comments = comments // Attach comments to post
		posts = append(posts, post)
	}

	categoryCounts := getCategoryCounts()

	data := struct {
		User           Static.User
		Posts          []Static.Post
		CategoryCounts map[int]int
	}{
		User:           Static.User{ID: userId, Email: email, Name: name},
		Posts:          posts,
		CategoryCounts: categoryCounts,
	}

	temp.Execute(w, data)
}
