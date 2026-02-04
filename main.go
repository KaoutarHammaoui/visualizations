package main

import (
	Handlers "GROUPIE-TRACKER/handlers"
	"fmt"
	"net/http"
)

func main() {

	fmt.Println("Serveur lancé sur : http://localhost:8080")

	http.HandleFunc("/", Handlers.Home)
	http.HandleFunc("/artist/", Handlers.HandlerGroupe)
	http.HandleFunc("/static/", Handlers.StaticHandler)

	http.ListenAndServe(":8080", nil)
}
