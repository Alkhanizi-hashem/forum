package Methods

import (
	"html/template"
	"net/http"
)

func Register(w http.ResponseWriter, r *http.Request) {
	temp, err := template.ParseFiles("html/register.html")
	if err != nil {
		ErrorRender(w, 500)
	}
	err = temp.Execute(w, 1)
}
