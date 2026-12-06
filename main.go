package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	conectarBanco()
	criarTabela()
	defer db.Close()
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ta funfando")
	})
	log.Println("servidor funfando na porta 8080")
	http.ListenAndServe(":8080", nil)
}
