package routes

import (
	"fmt"
	"net/http"
)

func NovasRotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", Home)
	return mux

}

//essas funcoes que sao chamdas pelas api, podemos colocar as logicas do banco de dados.
//entao aqui essa funcao pode chamar outra que estiver dentro de uma pasta models etc etc.

func Home(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Essa pagina eh a homePage")

}
