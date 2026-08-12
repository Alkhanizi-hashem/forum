# Forum

## Overview

Forum is a server-rendered discussion application written in Go. Visitors can browse categorized discussions and comments, while registered users can publish posts, comment, react with likes or dislikes, filter content, and maintain an authenticated session. Application data is stored in a local SQLite database and the site is served over HTTPS.

This repository is a portfolio mirror of a collaborative Reboot01 project and preserves the original contributor history.

## Implemented Features

- Guest access to the discussion feed
- Account registration with email validation and bcrypt password hashing
- Login by email or display name
- Random, database-backed session tokens stored in secure HTTP-only cookies
- Logout with browser-cookie and server-session cleanup
- Post creation with one or more categories
- Comments on discussions
- Like and dislike reactions for both posts and comments
- Feed filtering by category, the signed-in user's posts, and reacted-to posts
- Server-rendered HTML templates and static CSS assets
- Dedicated 400, 404, and 500 error templates
- Automatic SQLite database and table creation on first run
- Dockerfile and Compose scaffolding, with the current build limitation noted below

## Stack

- Go `net/http` and `html/template`
- SQLite through `github.com/mattn/go-sqlite3`
- `golang.org/x/crypto/bcrypt`
- HTML and CSS
- HTTPS/TLS
- Docker configuration files for a future container workflow

## Architecture and Project Structure

```text
.
|-- EP/                   # 400, 404, and 500 templates
|-- Methods/              # Routes, authentication, database setup, and handlers
|-- Security/             # Locally generated TLS files (gitignored)
|-- Static/               # Template data structures
|-- html/                 # Homepage, login, registration, post, and comment templates
|-- style/                # Static styles and assets
|-- compose.yaml          # Container build and host port mapping
|-- Dockerfile            # Go application image
|-- main.go               # Route registration and HTTPS server startup
|-- schema_output.sql     # Generated snapshot of the current database schema
`-- users.db              # Locally generated SQLite database (gitignored)
```

`main.go` initializes the database, registers the handlers, writes a schema snapshot, and starts the TLS server. The `Methods` package owns the shared SQLite connection and executes parameterized queries from request handlers. Go templates render the feed and forms on the server.

The runtime database, SQLite sidecars, certificates, and private keys are generated locally and ignored by Git. Private TLS keys are not bundled with the public mirror.

## Prerequisites

- Go `1.24.2` (the module declares Go `1.23` and selects toolchain `go1.24.2`)
- A C compiler and CGO support for `go-sqlite3`
- SQLite with the `sqlite3` command-line tool for category seeding
- OpenSSL for local TLS certificate generation
- A browser that can accept a local self-signed certificate

## TLS Setup

The HTTPS server requires `Security/key.pem` and `Security/cert.pem`. They are not bundled. Generate a local private key and self-signed certificate from the repository root:

```bash
mkdir -p Security
openssl req -x509 -newkey rsa:2048 -sha256 -nodes \
  -keyout Security/key.pem \
  -out Security/cert.pem \
  -days 365 \
  -subj "/CN=localhost"
```

Keep `Security/key.pem` private and do not commit it. The self-signed certificate is intended only for local development, so the browser may display a trust warning.

## Database Setup

The application uses `./users.db`. No database file is bundled. On the first run, SQLite creates the file and `Methods.InitDB()` creates missing tables for users, categories, posts, post reactions, comments, comment reactions, and sessions. Existing data is retained on later runs.

The application does not seed categories, but discussion creation requires category rows. After the first run has created `users.db`, run this exact seed command from the repository root:

```bash
sqlite3 users.db <<'SQL'
INSERT OR IGNORE INTO categories (id, name) VALUES
  (1, 'History'),
  (2, 'News'),
  (3, 'Science'),
  (4, 'Sport'),
  (5, 'Gaming');
SQL
```

These IDs match the category names used by the homepage. The command is safe to repeat because both the IDs and names are unique and `INSERT OR IGNORE` leaves existing rows unchanged.

At every startup, `schema_output.sql` is regenerated from the active database schema. Run the application from the repository root so the database, templates, styles, certificates, and schema-output path resolve correctly.

## Setup and Run

From the repository root, download modules and generate the local TLS files as described above:

```bash
go mod download
```

Start the application:

```bash
go run .
```

The first run creates `users.db` and its tables. In a second terminal, run the category seed command from the Database Setup section, then reload the application.

Open `https://localhost:8082` and accept the local certificate warning if prompted.

## Docker Status

The checked-in container configuration is not runnable as written. `compose.yaml` selects a build stage named `final`, but `Dockerfile` does not define that stage. The Dockerfile also advertises port `8000` while the application listens on `8082`. Use the local Go process above unless those configuration files are corrected.

If the build configuration is corrected, local `users.db` and TLS files must be supplied to the container. The Compose file does not define a database volume, so container-local database changes would not be guaranteed to survive container replacement.

## Configuration

- HTTPS listens on port `8082`.
- The SQLite path is fixed at `./users.db`.
- TLS files are fixed at `Security/cert.pem` and `Security/key.pem`.
- No environment variables or command-line options are implemented.
- The Compose file maps host port `8082` to container port `8082`, although its current build target is invalid.

## Usage

1. Browse `/` or `/homepage` to view discussions as a guest.
2. Open `/register` to create an account, then `/login` to authenticate by email or display name.
3. Use **New Discussion** to enter a title, content, and categories.
4. Filter the homepage by category, personal posts, or posts with a recorded reaction.
5. Open a discussion to add a comment.
6. Like or dislike posts and comments; selecting the same reaction again removes it.
7. Log out to delete the stored session token and return to guest mode.
