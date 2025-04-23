package Methods

import "net/http"

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	// Remove the cookie by setting its MaxAge to -1 (expires immediately)
	http.SetCookie(w, &http.Cookie{
		Name:   "user_email",
		Value:  "",
		Path:   "/",
		MaxAge: -1, // Forces expiration
	})

	// Redirect user back to homepage
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
