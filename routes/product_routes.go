package routes

import (
	"net/http"

	"github.com/yta-ux/gerenciamento-loja/controllers"
)

func RegisterProductRoutes(mux *http.ServeMux, ctrl *controllers.ProductController) {
	mux.HandleFunc("GET /produtos", ctrl.List)
	mux.HandleFunc("GET /produtos/{id}", ctrl.GetByID)
	mux.HandleFunc("POST /produtos", ctrl.Create)
}