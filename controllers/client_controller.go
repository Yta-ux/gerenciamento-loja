package controllers

import (
	"encoding/json"
	"net/http"

	"github.com/yta-ux/gerenciamento-loja/services"
)

type ClientController struct {
	clientService *services.ClientService
}

func NewClientController(s *services.ClientService) *ClientController {
	return &ClientController{clientService: s}
}

type CreateClientRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Create godoc
// @Summary      Cadastrar um novo cliente
// @Description  Registra um novo cliente no sistema com senha criptografada.
// @Tags         Clientes
// @Accept       json
// @Produce      json
// @Param        request body      CreateClientRequest  true  "Dados do cliente"
// @Success      201  {object}     model.Client
// @Failure      400  {object}     controllers.ErrorResponse "invalid request body"
// @Failure      409  {object}     controllers.ErrorResponse "email already exists"
// @Failure      500  {object}     controllers.ErrorResponse "internal server error"
// @Router       /clientes [post]
func (c *ClientController) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateClientRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	client, err := c.clientService.CreateClient(r.Context(), req.Name, req.Email, req.Password)
	if err != nil {
		respondWithError(w, mapErrorToHTTPStatus(err), err.Error())
		return
	}

	respondWithJSON(w, http.StatusCreated, client)
}

// GetByID godoc
// @Summary      Buscar cliente por ID
// @Description  Retorna os detalhes de um cliente cadastrado filtrando pelo ID.
// @Tags         Clientes
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "ID do cliente (UUID)"
// @Success      200  {object}  model.Client
// @Failure      404  {object}  controllers.ErrorResponse "client not found"
// @Failure      500  {object}  controllers.ErrorResponse "internal server error"
// @Router       /clientes/{id} [get]
func (c *ClientController) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	client, err := c.clientService.GetByID(r.Context(), id)
	if err != nil {
		respondWithError(w, mapErrorToHTTPStatus(err), err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, client)
}

// GetByEmail godoc
// @Summary      Buscar cliente por E-mail
// @Description  Retorna os detalhes de um cliente cadastrado através do endereço de e-mail.
// @Tags         Clientes
// @Accept       json
// @Produce      json
// @Param        email  query     string  true  "E-mail do cliente"
// @Success      200    {object}  model.Client
// @Failure      400    {object}  controllers.ErrorResponse "email query parameter required"
// @Failure      404    {object}  controllers.ErrorResponse "client not found"
// @Failure      500    {object}  controllers.ErrorResponse "internal server error"
// @Router       /clientes/buscar [get]
func (c *ClientController) GetByEmail(w http.ResponseWriter, r *http.Request) {
	email := r.URL.Query().Get("email")
	if email == "" {
		respondWithError(w, http.StatusBadRequest, "email query parameter required")
		return
	}

	client, err := c.clientService.GetByEmail(r.Context(), email)
	if err != nil {
		respondWithError(w, mapErrorToHTTPStatus(err), err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, client)
}

// ListAll godoc
// @Summary      Listar clientes com paginação
// @Description  Retorna uma lista paginada de clientes.
// @Tags         Clientes
// @Accept       json
// @Produce      json
// @Param        limit   query     int  false  "Quantidade limite de registros (padrão: 10)"
// @Param        offset  query     int  false  "Quantidade de registros a pular (padrão: 0)"
// @Success      200     {array}   model.Client
// @Failure      500     {object}  controllers.ErrorResponse "internal server error"
// @Router       /clientes [get]
func (c *ClientController) ListAll(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePagination(r)
	clients, err := c.clientService.List(r.Context(), limit, offset)
	if err != nil {
		respondWithError(w, mapErrorToHTTPStatus(err), err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, clients)
}