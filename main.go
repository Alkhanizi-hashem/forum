package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	_ "github.com/mattn/go-sqlite3"

	// "strconv"
	"text/template"
)

// Structs to hold the post, comment, and reaction data
type Post struct {
	ID      int
	Title   string
	Content string
	Author  string
	Comments []Comment
}

type Comment struct {
	ID      int
	Content string
	Author  string
	Likes   int
	Dislikes int
}

type User struct {
	ID    int
	Name  string
	Email string
}

var db *sql.DB

func initDB() {
	var err error
	db, err = sql.Open("sqlite3", "./users.db")
	if err != nil {
		log.Fatal(err)
	}

	query := `CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT,
    email TEXT UNIQUE,
    password TEXT
);

CREATE TABLE categories (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE
);

CREATE TABLE posts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER,
    category_id INTEGER,
    title TEXT,
    content TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id),
    FOREIGN KEY (category_id) REFERENCES categories(id)
);

CREATE TABLE likes (
    user_id INTEGER,
    post_id INTEGER,
    reaction TEXT CHECK(reaction IN ('like', 'dislike', 'none')) DEFAULT 'none',
    liked_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, post_id),
    FOREIGN KEY (user_id) REFERENCES users(id),
    FOREIGN KEY (post_id) REFERENCES posts(id)
);

CREATE TABLE comments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER,
    post_id INTEGER,
    content TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id),
    FOREIGN KEY (post_id) REFERENCES posts(id)
);

CREATE TABLE comment_likes (
    user_id INTEGER,
    comment_id INTEGER,
    reaction TEXT CHECK(reaction IN ('like', 'dislike', 'none')) DEFAULT 'none',
    liked_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, comment_id),
    FOREIGN KEY (user_id) REFERENCES users(id),
    FOREIGN KEY (comment_id) REFERENCES comments(id)
);

    )`
	statements := strings.Split(query, ";")
	for _, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}

		_, err := db.Exec(stmt)
		if err != nil {
			fmt.Errorf("error executing SQL: %w\nQuery: %s", err, stmt)
		}
	}
	fmt.Println("Database initialized!")
}


func SaveTableSchemasToFile(dbPath, outputFile string) error {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return fmt.Errorf("failed to open DB: %w", err)
	}
	defer db.Close()

	rows, err := db.Query(`SELECT name, sql FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'`)
	if err != nil {
		return fmt.Errorf("failed to query table schemas: %w", err)
	}
	defer rows.Close()

	file, err := os.Create(outputFile)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer file.Close()

	for rows.Next() {
		var tableName, createSQL string
		if err := rows.Scan(&tableName, &createSQL); err != nil {
			return err
		}

		// Write schema with some formatting
		file.WriteString(fmt.Sprintf("-- Table: %s\n", tableName))
		file.WriteString(createSQL + ";\n\n")
	}

	return nil
}

func path(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" && r.URL.Path != "/sign-in" {
		ErrorRender(w, 404)
		return
	}
	signinpage(w)
}
func signinpage(w http.ResponseWriter) {
	temp, err := template.ParseFiles("html/signinpage.html")
	if err != nil {
		ErrorRender(w, 500)
		return
	}
	err = temp.Execute(w, 1)
}

func InspectDatabase(dbPath string) error {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return fmt.Errorf("failed to open DB: %w", err)
	}
	defer db.Close()

	// Get all table names
	tables, err := db.Query(`SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'`)
	if err != nil {
		return fmt.Errorf("failed to query tables: %w", err)
	}
	defer tables.Close()

	for tables.Next() {
		var tableName string
		tables.Scan(&tableName)
		fmt.Printf("\n Table: %s\n", tableName)

		// Get table schema
		var schema string
		row := db.QueryRow("SELECT sql FROM sqlite_master WHERE name=?", tableName)
		row.Scan(&schema)
		fmt.Printf("Schema: %s\n", schema)

		// Get all rows
		rows, err := db.Query(fmt.Sprintf("SELECT * FROM %s", tableName))
		if err != nil {
			fmt.Printf("Failed to query rows: %v\n", err)
			continue
		}

		// Get column names
		cols, err := rows.Columns()
		if err != nil {
			return fmt.Errorf("failed to get columns: %w", err)
		}

		// Print all rows
		vals := make([]interface{}, len(cols))
		ptrs := make([]interface{}, len(cols))

		for i := range vals {
			ptrs[i] = &vals[i]
		}

		for rows.Next() {
			rows.Scan(ptrs...)
			for i, col := range cols {
				fmt.Printf("%s: %v\t", col, vals[i])
			}
			fmt.Println()
		}
		rows.Close()
	}

	return nil
}

func homepage(w http.ResponseWriter, r *http.Request) {
	temp, err := template.ParseFiles("html/homepage.html")
	if err != nil {
		ErrorRender(w, 500)
		return
	}
	err = temp.Execute(w, 1)
}

func registerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		name := r.FormValue("name")
		email := r.FormValue("email")
		password := r.FormValue("password") // Password stored as plain text

		// Insert user into the database
		_, err := db.Exec("INSERT INTO users (name, email, password) VALUES (?, ?, ?)", name, email, password)
		if err != nil {
			http.Error(w, "Error registering user", http.StatusInternalServerError)
			return
		}
		fmt.Fprintf(w, "Registration successful!")
	}
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		email := r.FormValue("email")
		password := r.FormValue("password")

		// Query user from the database
		row := db.QueryRow("SELECT password FROM users WHERE email = ?", email)

		var storedPassword string
		err := row.Scan(&storedPassword)
		if err != nil {
			http.Error(w, "Invalid email or password", http.StatusUnauthorized)
			return
		}

		// Compare the passwords directly
		if password != storedPassword {
			http.Error(w, "Invalid email or password", http.StatusUnauthorized)
			return
		}

		fmt.Fprintf(w, "Login successful!")
	}
}

func ErrorRender(w http.ResponseWriter, e int) {
	if e == 400 {
		temp, err := template.ParseFiles("EP/400.html")
		if err != nil {
			ErrorRender(w, 500)
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		temp.Execute(w, e)
	}

	if e == 404 {
		temp, err := template.ParseFiles("EP/404.html")
		if err != nil {
			ErrorRender(w, 500)
			return
		}
		w.WriteHeader(http.StatusNotFound)
		temp.Execute(w, e)
	}

	if e == 500 {
		temp, err := template.ParseFiles("EP/500.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		temp.Execute(w, e)
	}
}

func likePost(w http.ResponseWriter, r *http.Request) {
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

// Route for disliking a post
func dislikePost(w http.ResponseWriter, r *http.Request) {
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

func getPosts(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT p.id, p.title, p.content, u.name FROM posts p JOIN users u ON p.user_id = u.id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	posts := []struct {
		ID      int
		Title   string
		Content string
		Author  string
	}{}

	for rows.Next() {
		var p struct {
			ID      int
			Title   string
			Content string
			Author  string
		}
		err := rows.Scan(&p.ID, &p.Title, &p.Content, &p.Author)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		posts = append(posts, p)
	}

	// Render HTML template with posts
	tmpl, err := template.ParseFiles("posts.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, posts)
}

func getPostsWithComments(w http.ResponseWriter, r *http.Request) {
	// Query to get posts along with their authors
	rows, err := db.Query(`
		SELECT p.id, p.title, p.content, u.name 
		FROM posts p
		JOIN users u ON p.user_id = u.id
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var posts []Post

	// Loop through each post and get associated comments and reactions
	for rows.Next() {
		var post Post
		err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.Author)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Get comments for this post
		commentRows, err := db.Query(`
			SELECT c.id, c.content, u.name 
			FROM comments c 
			JOIN users u ON c.user_id = u.id 
			WHERE c.post_id = ?`, post.ID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Fetch each comment
		var comments []Comment
		for commentRows.Next() {
			var comment Comment
			err := commentRows.Scan(&comment.ID, &comment.Content, &comment.Author)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			// Get reactions (likes/dislikes) for the comment
			var likeCount, dislikeCount int
			err = db.QueryRow(`
				SELECT COUNT(*) FROM comment_likes WHERE comment_id = ? AND reaction = 'like'`, comment.ID).Scan(&likeCount)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			err = db.QueryRow(`
				SELECT COUNT(*) FROM comment_likes WHERE comment_id = ? AND reaction = 'dislike'`, comment.ID).Scan(&dislikeCount)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			// Add comment's likes/dislikes to the comment struct
			comment.Likes = likeCount
			comment.Dislikes = dislikeCount

			// Add comment to the post
			comments = append(comments, comment)
		}
		post.Comments = comments
		posts = append(posts, post)
	}

	// Render HTML template with posts and their comments
	tmpl, err := template.ParseFiles("posts_with_comments.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, posts)
}
func main() {
	initDB()
	//InspectDatabase("users.db")

	erro := SaveTableSchemasToFile("users.db", "schema_output.sql")
	if erro != nil {
		log.Fatalf(" Error: %v", erro)
	}
	var err error
	http.HandleFunc("/", path)
	http.HandleFunc("/login", loginHandler)
	http.HandleFunc("/register", registerHandler) // Added route for registration
	http.HandleFunc("/homepage", homepage)
	http.Handle("/style/", http.StripPrefix("/style/", http.FileServer(http.Dir("style"))))

	port := 8080
	p := strconv.Itoa(port)
	fmt.Printf("server started on port %s"+"\n"+"http://localhost:%s"+"\n", p, p)
	err = http.ListenAndServe(":"+fmt.Sprint(port), nil)
	if err != nil {
		fmt.Println("error starting server: ", err)
		os.Exit(0)
	}
}
