package controllers

import (
	"encoding/json"
	"net/http"

	"github.com/yta-ux/gerenciamento-loja/services"
)

type ProductController struct {
	productService *services.ProductService
}

func NewProductController(s *services.ProductService) *ProductController {
	return &ProductController{productService: s}
}

func (p *ProductController) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name  string  `json:"name"`
		Price float64 `json:"price"`
		Stock int     `json:"stock"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	product, err := p.productService.Create(r.Context(), req.Name, req.Price, req.Stock)
	if err != nil {
		respondWithError(w, mapErrorToHTTPStatus(err), err.Error())
		return
	}

	respondWithJSON(w, http.StatusCreated, product)
}

func (p *ProductController) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	product, err := p.productService.GetByID(r.Context(), id)
	if err != nil {
		respondWithError(w, mapErrorToHTTPStatus(err), err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, product)
}

func (p *ProductController) List(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePagination(r)
	products, err := p.productService.List(r.Context(), limit, offset)
	if err != nil {
		respondWithError(w, mapErrorToHTTPStatus(err), err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, products)
}
