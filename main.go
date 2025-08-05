package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"projeto/model"
)

var clientes = []model.Cliente{
	{ID: 1, Nome: "Kauan", Email: "teste@gmail.com"},
	{ID: 2, Nome: "Vanessa", Email: "teste2@gmail.com"},
}

func listarClientes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Nao permitido", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-type", "application/json")
	json.NewEncoder(w).Encode(clientes)
}

func main() {
	http.HandleFunc("/cliente", listarClientes)
	fmt.Println("Rodando na porta 8080")
	http.ListenAndServe(":8080", nil)
}
