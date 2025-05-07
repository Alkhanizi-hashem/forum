package Methods

import "net/http"

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:   "user",
		Value:  "0",
		Path:   "/",
		MaxAge: -1, 
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
