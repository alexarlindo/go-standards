package routes

import (
	"fmt"
	"net/http"
)

func Reacts() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/reacts", reacts)
	return mux
}

func reacts(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Reacoes registadas na API")
}
