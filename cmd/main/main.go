package main

import (
	"fmt"
	"go_standars/internal/routes"
	"net/http"
)

func main() {
	//posts := routes.Posts()
	//usuarios := routes.Users()
	//home := routes.NovasRotas()
	//reacts := routes.Reacts()
	//comentarios := routes.Comentarios()

	//para eu rodar todas as routas.
	mainMux := http.NewServeMux()
	mainMux.Handle("/", routes.NovasRotas())
	mainMux.Handle("/reacts", routes.Reacts())
	mainMux.Handle("/comentarios", routes.Comentarios())
	mainMux.Handle("/posts", routes.Posts())
	mainMux.Handle("/users", routes.Users())

	port := 3000
	addr := fmt.Sprintf(":%d", port)

	fmt.Printf("O servidor esta a rodar na porta http://localhost%s\n", addr)
	//err := http.ListenAndServe(addr, usuarios) ou qualquer nome da routa que fosse
	err := http.ListenAndServe(addr, mainMux)
	if err != nil {
		panic(err)
	}
}
