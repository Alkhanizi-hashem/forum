package Methods

import (
	"net/http"
)

func Path(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" && r.URL.Path != "/homepage" {
		ErrorRender(w, 404)
	}
	Homepage(w, r)
}
