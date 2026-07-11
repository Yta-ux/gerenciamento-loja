package main

import (
	"fmt"
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger"
	"github.com/yta-ux/gerenciamento-loja/config"
	"github.com/yta-ux/gerenciamento-loja/controllers"
	"github.com/yta-ux/gerenciamento-loja/database"
	_ "github.com/yta-ux/gerenciamento-loja/docs"
	"github.com/yta-ux/gerenciamento-loja/repository"
	"github.com/yta-ux/gerenciamento-loja/routes"
	"github.com/yta-ux/gerenciamento-loja/services"
)

// @title           Gerenciamento de Loja API
// @version         1.0
// @description     API de gerenciamento de pedidos, produtos e clientes.
// @host            localhost:8080
// @BasePath        /

func main() {
	cfg := config.LoadConfig()
	dbPool, err := database.Connect()

	if err != nil {
		fmt.Println("Failed to connect to database:", err)
		return
	}

	defer dbPool.Close()
	fmt.Println("Connected to database!")
	

	clientRepo := repository.NewClientRepository(dbPool)
	productRepo := repository.NewProductRepository(dbPool)
	orderRepo := repository.NewOrderRepository(dbPool)

	clientService := services.NewClientService(clientRepo)
	productService := services.NewProductService(productRepo)
	orderService := services.NewOrderService(orderRepo, clientRepo, productRepo)
	
	
	clientCtrl := controllers.NewClientController(clientService)
	productCtrl := controllers.NewProductController(productService)
	orderCtrl := controllers.NewOrderController(orderService)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /ping", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("pong! Banco conectado!"))
	})
	mux.Handle("GET /swagger/", httpSwagger.WrapHandler)
	
	routes.RegisterClientRoutes(mux, clientCtrl)
	routes.RegisterProductRoutes(mux, productCtrl)
	routes.RegisterOrderRoutes(mux, orderCtrl)

    fmt.Println("Servidor rodando na porta " + cfg.Port)
    http.ListenAndServe(":" + cfg.Port, mux)
	
}