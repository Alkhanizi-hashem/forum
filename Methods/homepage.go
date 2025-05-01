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
	tmpl, err := template.ParseFiles("html/homepage.html")
	if err != nil {
		ErrorRender(w, 500, "Template error")
		return
	}

	email := "Guest"
	userId := "0"
	name := "Guest"

	// ✅ Get cookies
	userCookie, err1 := r.Cookie("user")
	tokenCookie, err2 := r.Cookie("session_token")

	if err1 == nil && err2 == nil && userCookie.Value != "" && tokenCookie.Value != "" {
		userId = userCookie.Value
		sessionToken := tokenCookie.Value

		tempid, err := strconv.Atoi(userId)
		if err == nil {
			var storedToken string
			err := db.QueryRow("SELECT session_token FROM users WHERE id = ?", tempid).Scan(&storedToken)
			if err == nil && storedToken == sessionToken {
				db.QueryRow("SELECT email FROM users WHERE id = ?", tempid).Scan(&email)
				db.QueryRow("SELECT name FROM users WHERE id = ?", tempid).Scan(&name)
			} else {
				// ❌ Invalid session — clear cookies and redirect
				http.SetCookie(w, &http.Cookie{Name: "user", Value: "", Path: "/", MaxAge: -1})
				http.SetCookie(w, &http.Cookie{Name: "session_token", Value: "", Path: "/", MaxAge: -1})
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}
		}
	}

	categoryID := r.URL.Query().Get("category")
	filters := r.URL.Query()["filter"]
	activeFilters := map[string]bool{}
	for _, f := range filters {
		activeFilters[f] = true
	}
	if categoryID == "" {
		categoryID = "all"
	}

	query := `
		SELECT p.id, p.title, p.content, p.category_id, u.name, p.created_at,
		COALESCE((SELECT COUNT(*) FROM likes WHERE post_id = p.id AND reaction = 'like'), 0),
		COALESCE((SELECT COUNT(*) FROM likes WHERE post_id = p.id AND reaction = 'dislike'), 0)
		FROM posts p
		JOIN users u ON p.user_id = u.id
	`

	conditions := []string{}
	args := []interface{}{}

	if activeFilters["user"] && userId != "0" {
		conditions = append(conditions, "p.user_id = ?")
		args = append(args, userId)
	}

	if activeFilters["liked"] && userId != "0" {
		conditions = append(conditions, "p.id IN (SELECT post_id FROM likes WHERE user_id = ?)")
		args = append(args, userId)
	}

	if categoryID != "all" {
		conditions = append(conditions, "p.category_id LIKE ?")
		args = append(args, "%"+categoryID+"%")
	}
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY p.created_at DESC"

	rows, err := db.Query(query, args...)
	if err != nil {
		fmt.Println("Post query failed:", err)
		ErrorRender(w, 500, "")
		return
	}
	defer rows.Close()

	var posts []Static.Post
	for rows.Next() {
		var post Static.Post
		var createdAt time.Time
		var categoryStr string

		err := rows.Scan(
			&post.ID, &post.Title, &post.Content, &categoryStr,
			&post.Author, &createdAt, &post.LikeCount, &post.DislikeCount,
		)
		if err != nil {
			fmt.Println("Post scan error:", err)
			continue
		}

		post.CreatedAt = createdAt.Format("January 2, 2006 15:04")
		post.CategoryID = strings.Split(categoryStr, ",")

		// Load comments
		var comments []Static.Comment
		cRows, err := db.Query(`
			SELECT c.id, c.content, u.name, c.created_at,
			COALESCE((SELECT COUNT(*) FROM comment_likes WHERE comment_id = c.id AND reaction = 'like'), 0),
			COALESCE((SELECT COUNT(*) FROM comment_likes WHERE comment_id = c.id AND reaction = 'dislike'), 0)
			FROM comments c
			JOIN users u ON c.user_id = u.id
			WHERE c.post_id = ?
			ORDER BY c.created_at ASC
		`, post.ID)
		if err != nil {
			fmt.Println("Comment query failed:", err)
			continue
		}
		defer cRows.Close()

		for cRows.Next() {
			var comment Static.Comment
			var cTime time.Time
			err := cRows.Scan(
				&comment.ID, &comment.Content, &comment.Author, &cTime,
				&comment.LikeCount, &comment.DislikeCount,
			)
			if err != nil {
				fmt.Println("Comment scan error:", err)
				continue
			}
			comment.CreatedAt = cTime.Format("January 2, 2006 15:04")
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

	tmpl.Execute(w, data)
}
