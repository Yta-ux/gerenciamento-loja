package main

import (

	"fmt"
	"net/http"

	"github.com/yta-ux/gerenciamento-loja/config"
	"github.com/yta-ux/gerenciamento-loja/database"
)

func main() {
	cfg := config.LoadConfig()
	dbPool, err := database.Connect()

	if err != nil {
		fmt.Println("Failed to connect to database:", err)
		return
	}

	defer dbPool.Close()
	fmt.Println("Connected to database!")
	

	mux := http.NewServeMux()
    mux.HandleFunc("GET /ping", func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("pong! Banco conectado!"))
    })

    fmt.Println("Servidor rodando na porta " + cfg.Port)
    http.ListenAndServe(":" + cfg.Port, mux)
	
}