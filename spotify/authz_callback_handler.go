package spotify

import "net/http"

func CallbackHandler(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "missing authorization code", http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, "/authzsuccess", http.StatusFound)
}
