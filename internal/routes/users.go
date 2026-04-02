package routes

import (
	"fmt"
	"net/http"
)

func Users() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/users", usuarios)
	return mux
}

func usuarios(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Usuarios registados na API")
}
