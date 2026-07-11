package routes

import (
	"net/http"

	"github.com/yta-ux/gerenciamento-loja/controllers"
)

func RegisterOrderRoutes(mux *http.ServeMux, ctrl *controllers.OrderController) {
	mux.HandleFunc("GET /pedidos", ctrl.List)
	mux.HandleFunc("GET /pedidos/{id}", ctrl.GetByID)
	mux.HandleFunc("GET /pedidos/pagos", ctrl.ListPaidOrders)
	mux.HandleFunc("POST /pedidos", ctrl.Create)
	mux.HandleFunc("POST /pedidos/{id}/pagar", ctrl.Pay)
	mux.HandleFunc("POST /pedidos/{id}/cancelar", ctrl.Cancel)
}