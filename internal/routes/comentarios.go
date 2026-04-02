package routes

import (
	"fmt"
	"net/http"
)

func Comentarios() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/comentarios", comentarios)
	return mux
}

func comentarios(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Comentarios registados na API")
}
