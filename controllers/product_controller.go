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

type CreateProductRequest struct {
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	Stock int     `json:"stock"`
}

// Create godoc
// @Summary      Cadastrar um novo produto
// @Description  Adiciona um novo produto ao estoque da loja.
// @Tags         Produtos
// @Accept       json
// @Produce      json
// @Param        request body      CreateProductRequest  true  "Dados do produto"
// @Success      201  {object}     model.Product
// @Failure      400  {object}     controllers.ErrorResponse "invalid request body"
// @Failure      500  {object}     controllers.ErrorResponse "internal server error"
// @Router       /produtos [post]
func (p *ProductController) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateProductRequest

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

// GetByID godoc
// @Summary      Buscar produto por ID
// @Description  Retorna os detalhes de um produto cadastrado filtrando pelo ID.
// @Tags         Produtos
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "ID do produto (UUID)"
// @Success      200  {object}  model.Product
// @Failure      404  {object}  controllers.ErrorResponse "product not found"
// @Failure      500  {object}  controllers.ErrorResponse "internal server error"
// @Router       /produtos/{id} [get]
func (p *ProductController) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	product, err := p.productService.GetByID(r.Context(), id)
	if err != nil {
		respondWithError(w, mapErrorToHTTPStatus(err), err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, product)
}

// List godoc
// @Summary      Listar produtos com paginação
// @Description  Retorna uma lista paginada de produtos cadastrados.
// @Tags         Produtos
// @Accept       json
// @Produce      json
// @Param        limit   query     int  false  "Quantidade limite de registros (padrão: 10)"
// @Param        offset  query     int  false  "Quantidade de registros a pular (padrão: 0)"
// @Success      200     {array}   model.Product
// @Failure      500     {object}  controllers.ErrorResponse "internal server error"
// @Router       /produtos [get]
func (p *ProductController) List(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePagination(r)
	products, err := p.productService.List(r.Context(), limit, offset)
	if err != nil {
		respondWithError(w, mapErrorToHTTPStatus(err), err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, products)
}
