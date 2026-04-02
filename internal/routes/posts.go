package routes

import (
	"fmt"
	"net/http"
)

func Posts() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/posts", post)
	return mux
}

func post(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Desabafos registados na API")
}
