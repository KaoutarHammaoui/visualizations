package Handlers

import (
	"os"
	"net/http"
)

func StaticHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/static/" || r.URL.Path == "/static" {
		HandleError(w, http.StatusNotFound, "Page non trouvée")
		return
	}
	_, err := os.Stat("web"+r.URL.Path)
	if err != nil {
		HandleError(w, http.StatusNotFound, "Page non trouvée")
		return
	}
	http.ServeFile(w, r, "web"+r.URL.Path)
}