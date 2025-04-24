package Static

import "database/sql"

type Post struct {
	ID         int
	Title      string
	Content    string
	Author     string
	CreatedAt  string
	CatagoryID int
	Comments   []Comment
}

type Comment struct {
	ID       int
	Content  string
	Author   string
	Likes    int
	Dislikes int
}

type User struct {
	ID    string
	Name  string
	Email string
}

var db *sql.DB
