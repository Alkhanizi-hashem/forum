package Methods

import (
	"html/template"
	"net/http"
)

func NewDisscutionHandler(w http.ResponseWriter, r *http.Request) {
	temp, err := template.ParseFiles("html/newDiscussion.html")
	if err != nil {
		ErrorRender(w, 500)
	}
	err = temp.Execute(w, 1)
}
