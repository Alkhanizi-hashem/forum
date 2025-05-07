package Methods

import "net/http"

func IsAuthenticated(r *http.Request) (bool, int) {
	cookie, err := r.Cookie("session")
	if err != nil || cookie.Value == "" {
		return false, 0 
	}

	var userID int
	var dbSessionToken string
	err = db.QueryRow("SELECT id, session_token FROM users WHERE session_token = ?", cookie.Value).Scan(&userID, &dbSessionToken)
	if err != nil || dbSessionToken != cookie.Value {
		return false, 0 
	}

	return true, userID
}
