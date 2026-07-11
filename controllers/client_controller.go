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

func (c *ClientController) Create(w http.ResponseWriter, r *http.Request){
	var req struct{
		Name string `json:"name"`
		Email string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil{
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

func (c *ClientController) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	client, err := c.clientService.GetByID(r.Context(), id)

	if err != nil {
		respondWithError(w, mapErrorToHTTPStatus(err), err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, client)
}

func (c *ClientController) GetByEmail(w http.ResponseWriter, r *http.Request){
	email := r.URL.Query().Get("email")

	if email == ""{
		respondWithError(w, http.StatusBadRequest, "email query parameter required")
		return
	}

	client, err := c.clientService.GetByEmail(r.Context(), email)
	if err != nil{
		respondWithError(w, mapErrorToHTTPStatus(err), err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, client)
}

func (c *ClientController) ListAll(w http.ResponseWriter, r *http.Request){
	limit, offset := parsePagination(r)

	clients, err := c.clientService.List(r.Context(), limit, offset)

	if err != nil {
		respondWithError(w, mapErrorToHTTPStatus(err), err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, clients)
}