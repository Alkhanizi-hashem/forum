package Methods

import (
	"html/template"
	"net/http"
)

func Homepage(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("user_email")
	userMode := "Guest" // Default mode

	if err == nil {
		userMode = cookie.Value // If logged in, use the email from cookie
	}

	temp, err := template.ParseFiles("html/homepage.html")
	if err != nil {
		ErrorRender(w, 500)
	}
	// Pass userMode to the template
	temp.Execute(w, map[string]string{"UserMode": userMode})

}
