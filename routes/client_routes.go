package routes

import (
	"net/http"

	"github.com/yta-ux/gerenciamento-loja/controllers"
)

func RegisterClientRoutes(mux *http.ServeMux, ctrl *controllers.ClientController) {
	mux.HandleFunc("POST /clientes", ctrl.Create)
	mux.HandleFunc("GET /clientes/{id}", ctrl.GetByID)
	mux.HandleFunc("GET /clientes/buscar", ctrl.GetByEmail)
	mux.HandleFunc("GET /clientes", ctrl.ListAll)
}
