package Methods

import (
	"database/sql"
	"fmt"
	"forum/Static"
	"html/template"
	"net/http"
	"strconv"
)

func Homepage(w http.ResponseWriter, r *http.Request) {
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
			fmt.Print(err)
		}
		E := db.QueryRow("SELECT email FROM users WHERE id = ?", tempid)
		E.Scan(&email)
		N := db.QueryRow("SELECT name FROM users WHERE id = ?", tempid)
		N.Scan(&name)
	}
	var rows *sql.Rows

	categoryID := r.URL.Query().Get("category")

	query := "SELECT p.id, p.title, p.content, p.category_id, u.name AS author, p.created_at FROM posts p JOIN users u ON p.user_id = u.id"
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
		err = rows.Scan(&post.ID, &post.Title, &post.Content, &post.CatagoryID, &post.Author, &post.CreatedAt)
		if err != nil {
			fmt.Println("Error scanning post:", err)
			continue
		}
		posts = append(posts, post)
	}

	temp, err := template.ParseFiles("html/homepage.html")
	if err != nil {
		ErrorRender(w, 500)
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

	// fmt.Print(data)
	temp.Execute(w, data)

}
